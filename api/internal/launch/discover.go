package launch

import (
	"bytes"
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	dbc "github.com/MeteoraAg/dbc-go/generated"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

// DBC pool layout: config at byte 72, creator at 104, base mint at 136.
const (
	poolConfigAt  = 72
	poolCreatorAt = 104
)

// discovery keeps the last complete pool list for each shared config.
type discovery struct {
	sync.RWMutex
	pools map[solana.PublicKey][]Market
}

// Watch refreshes listed markets from the program until ctx ends.
func (s *Service) Watch(ctx context.Context, every time.Duration, report func(error)) {
	for {
		op, cancel := context.WithTimeout(ctx, 25*time.Second)
		err := s.Refresh(op)
		cancel()
		if err != nil && ctx.Err() == nil {
			report(err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(every):
		}
	}
}

// Refresh reads every pool created on a listed parent's shared config. A failed
// query keeps that parent's previous list.
func (s *Service) Refresh(ctx context.Context) error {
	var failed error
	for _, p := range listedParents {
		rows, err := s.poolsOn(ctx, p)
		if err != nil {
			failed = errors.Join(failed, err)
			continue
		}
		s.discovered.Lock()
		if s.discovered.pools == nil {
			s.discovered.pools = map[solana.PublicKey][]Market{}
		}
		s.discovered.pools[p.Config] = rows
		s.discovered.Unlock()
	}
	return failed
}

func (s *Service) poolsOn(ctx context.Context, p Parent) ([]Market, error) {
	at, size := uint64(poolCreatorAt), uint64(2*solana.PublicKeyLength)
	rows, err := s.RPC.GetProgramAccountsWithOpts(ctx, dbc.ProgramID, &rpc.GetProgramAccountsOpts{
		Commitment: rpc.CommitmentConfirmed, Encoding: solana.EncodingBase64,
		DataSlice: &rpc.DataSlice{Offset: &at, Length: &size},
		Filters:   []rpc.RPCFilter{{Memcmp: &rpc.RPCFilterMemcmp{Offset: poolConfigAt, Bytes: p.Config[:]}}},
	})
	if err != nil {
		return nil, err
	}
	found := []Market{}
	for _, row := range rows {
		if row.Account == nil || row.Account.Data == nil {
			continue
		}
		if m, ok := poolMarket(p, row.Pubkey, row.Account.Data.GetBinary()); ok {
			found = append(found, m)
		}
	}
	slices.SortFunc(found, func(a, b Market) int { return bytes.Compare(a.Mint[:], b.Mint[:]) })
	return found, nil
}

// poolMarket rebuilds a market from its creator and mint, and accepts it only
// when those derive the address the pool was found at.
func poolMarket(p Parent, address solana.PublicKey, data []byte) (Market, bool) {
	if len(data) != 2*solana.PublicKeyLength {
		return Market{}, false
	}
	m := Market{Builder: solana.PublicKeyFromBytes(data[:32]), Artist: treasury, Config: p.Config, Mint: solana.PublicKeyFromBytes(data[32:]), QuoteMint: p.Mint}
	pool, err := m.Pool()
	return m, err == nil && pool == address && m.validate() == nil
}

func (s *Service) discoveredMarkets() []Market {
	s.discovered.RLock()
	defer s.discovered.RUnlock()
	var rows []Market
	for _, p := range listedParents {
		rows = append(rows, s.discovered.pools[p.Config]...)
	}
	return rows
}

// hidden holds mints the operator keeps off the public list.
func hidden() map[string]bool {
	mints := map[string]bool{}
	for _, mint := range strings.Split(os.Getenv("CANON_HIDDEN_MINTS"), ",") {
		if mint = strings.TrimSpace(mint); mint != "" {
			mints[mint] = true
		}
	}
	return mints
}

// Markets lists the embedded catalog, then pools found on shared configs, then
// markets this server saved itself, which covers a pool found by no query yet.
func (s *Service) Markets() ([]Market, error) {
	rows, err := Catalog()
	if err != nil {
		return nil, err
	}
	rows = append(slices.Clone(rows), s.discoveredMarkets()...)
	if s.Studio != nil {
		s.Studio.mu.RLock()
		rows = append(rows, s.Studio.parents...)
		s.Studio.mu.RUnlock()
	}
	skip := hidden()
	listed := []Market{}
	for _, m := range rows {
		if skip[m.Mint.String()] || (!m.QuoteMint.IsZero() && !CurrentParent(m.QuoteMint)) {
			continue
		}
		skip[m.Mint.String()] = true
		listed = append(listed, m)
	}
	return listed, nil
}
