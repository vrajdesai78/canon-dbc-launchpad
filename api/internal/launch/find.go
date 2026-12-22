package launch

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	dbc "github.com/MeteoraAg/dbc-go/generated"
	"github.com/MeteoraAg/dbc-go/helpers"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/vrajdesai78/canon/api/internal/flight"
)

// ErrBusy means too many unlisted tokens are being looked up at once.
var ErrBusy = errors.New("token lookup is busy")

const (
	maxFound    = 1024
	maxLookups  = 4
	missFor     = 30 * time.Second
	notCanon    = Invalid("no Canon market for this mint")
	configLimit = 16
	poolMintAt  = 136 // Base mint offset in a DBC pool account.
)

type finding struct {
	market Market
	until  time.Time // Zero for a found market, which never changes identity.
}

// finder remembers lookups by mint, including recent misses.
type finder struct {
	sync.Mutex
	seen  map[solana.PublicKey]finding
	group flight.Group[solana.PublicKey, Market]
	busy  int
}

// Find identifies any market that pays Canon's treasury, listed or not, from
// its mint alone. Terms are checked against the Canon preset before it returns.
func (s *Service) Find(ctx context.Context, mint solana.PublicKey) (Market, error) {
	rows, err := s.known()
	if err != nil {
		return Market{}, err
	}
	if i := slices.IndexFunc(rows, func(m Market) bool { return m.Mint == mint }); i >= 0 {
		return rows[i], nil
	}
	f := &s.finder
	recall := func() (Market, error, bool) {
		f.Lock()
		defer f.Unlock()
		v, ok := f.seen[mint]
		switch {
		case !ok || (!v.until.IsZero() && time.Now().After(v.until)):
			return Market{}, nil, false
		case !v.until.IsZero():
			return Market{}, notCanon, true
		}
		return v.market, nil, true
	}
	if m, err, ok := recall(); ok {
		return m, err
	}
	return f.group.Do(ctx, mint, func(ctx context.Context) (Market, error) {
		if m, err, ok := recall(); ok {
			return m, err
		}
		f.Lock()
		if f.busy >= maxLookups {
			f.Unlock()
			return Market{}, ErrBusy
		}
		f.busy++
		f.Unlock()
		m, err := s.search(ctx, mint)
		f.Lock()
		defer f.Unlock()
		f.busy--
		var invalid Invalid
		if err != nil && !errors.As(err, &invalid) {
			return m, err
		}
		if f.seen == nil || len(f.seen) >= maxFound {
			f.seen = map[solana.PublicKey]finding{}
		}
		v := finding{market: m}
		if err != nil {
			v.until, err = time.Now().Add(missFor), notCanon
		}
		f.seen[mint] = v
		return m, err
	})
}

func (s *Service) search(ctx context.Context, mint solana.PublicKey) (Market, error) {
	if mint.IsZero() || !mint.IsOnCurve() {
		return Market{}, notCanon
	}
	// The SDK lists pools by config or creator, not by mint.
	rows, err := s.RPC.GetProgramAccountsWithOpts(ctx, dbc.ProgramID, &rpc.GetProgramAccountsOpts{
		Commitment: rpc.CommitmentConfirmed, Encoding: solana.EncodingBase64,
		Filters: []rpc.RPCFilter{
			{Memcmp: &rpc.RPCFilterMemcmp{Offset: 0, Bytes: dbc.VirtualPoolDiscriminator}},
			{Memcmp: &rpc.RPCFilterMemcmp{Offset: poolMintAt, Bytes: mint[:]}},
		},
	})
	if err != nil {
		return Market{}, err
	}
	for _, row := range rows {
		if row.Account == nil || row.Account.Data == nil {
			continue
		}
		pool, err := helpers.DeserializePool(row.Account.Data.GetBinary())
		if err != nil {
			return Market{}, err
		}
		c, err := s.DBC.GetPoolConfig(ctx, pool.Config)
		if err != nil {
			return Market{}, err
		}
		if c.FeeClaimer != treasury {
			continue
		}
		p, err := s.LearnParent(ctx, c.QuoteMint)
		if err != nil {
			return Market{}, err
		}
		m, ok := poolMarket(p.Mint, pool.Config, row.Pubkey, pool.Creator, pool.BaseMint)
		if ok && m.check(c) == nil {
			return m, nil
		}
	}
	return Market{}, notCanon
}

// SharedConfig finds a config new launches can reuse. Listed parents have fixed
// addresses. Others return the lowest valid address so clients agree.
func (s *Service) SharedConfig(ctx context.Context, p Parent, target uint64) (solana.PublicKey, bool, error) {
	if !p.Accepts(target) {
		return solana.PublicKey{}, false, Invalid("unsupported graduation target")
	}
	for _, c := range p.Curves {
		if c.Target == target {
			return c.Config, true, nil
		}
	}
	none, zero := uint64(0), uint64(0)
	rows, err := s.RPC.GetProgramAccountsWithOpts(ctx, dbc.ProgramID, &rpc.GetProgramAccountsOpts{
		Commitment: rpc.CommitmentConfirmed, Encoding: solana.EncodingBase64,
		DataSlice: &rpc.DataSlice{Offset: &zero, Length: &none},
		Filters:   []rpc.RPCFilter{{Memcmp: &rpc.RPCFilterMemcmp{Offset: 8, Bytes: append(p.Mint.Bytes(), treasury[:]...)}}},
	})
	if err != nil {
		return solana.PublicKey{}, false, err
	}
	slices.SortFunc(rows, func(a, b *rpc.KeyedAccount) int { return slices.Compare(a.Pubkey[:], b.Pubkey[:]) })
	for _, row := range rows[:min(len(rows), configLimit)] {
		c, err := s.DBC.GetPoolConfig(ctx, row.Pubkey)
		if err != nil {
			return solana.PublicKey{}, false, err
		}
		if c.MigrationQuoteThreshold == target && (Market{Treasury: treasury, QuoteMint: p.Mint}).check(c) == nil {
			return row.Pubkey, true, nil
		}
	}
	return solana.PublicKey{}, false, nil
}
