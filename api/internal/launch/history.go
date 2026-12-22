package launch

import (
	"context"
	"errors"
	"math/big"
	"strconv"
	"sync"
	"time"

	"github.com/MeteoraAg/dbc-go/common"
	"github.com/MeteoraAg/dbc-go/helpers"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/vrajdesai78/canon/api/internal/flight"
)

// Fill is a finalized net swap across one pool's classic SPL vaults.
type Fill struct {
	Cap       string `json:"estimatedMarketCap,omitempty"`
	Payer     string `json:"payer"`
	Venue     string `json:"venue"`
	Signature string `json:"signature"`
	At        int64  `json:"at"`
	Side      string `json:"side"`
	Price     string `json:"price"`
	Quote     string `json:"quote"`
	Base      string `json:"base"`
}

// History uses a bounded scan. Never extrapolate incomplete coverage to a full day.
type History struct {
	Fills    []Fill `json:"fills"`
	Complete bool   `json:"complete24h"`
	AsOf     int64  `json:"asOf"`
}

func vaultBalance(rows []rpc.TokenBalance, keys solana.PublicKeySlice, vault, mint solana.PublicKey) *big.Int {
	for _, b := range rows {
		if int(b.AccountIndex) < len(keys) && keys[b.AccountIndex] == vault && b.Mint == mint && b.UiTokenAmount != nil {
			v, _ := new(big.Int).SetString(b.UiTokenAmount.Amount, 10)
			return v
		}
	}
	return nil
}

// During bonding, exclude unsold inventory at the end of this transaction.
// After graduation use fixed issuance including LP inventory, before subsequent burns.
func fillCap(price *big.Rat, venue string, reserve *big.Int) string {
	issued := uint64(supply)
	if venue == "dbc" {
		if reserve == nil || !reserve.IsUint64() || reserve.Uint64() > issued {
			return ""
		}
		issued -= reserve.Uint64()
	}
	return new(big.Rat).Mul(price, units(issued, 1000000)).FloatString(16)
}

func vaultChange(meta *rpc.TransactionMeta, keys solana.PublicKeySlice, vault, mint solana.PublicKey) (*big.Int, bool) {
	balance := func(rows []rpc.TokenBalance) *big.Int { return vaultBalance(rows, keys, vault, mint) }
	pre, post := balance(meta.PreTokenBalances), balance(meta.PostTokenBalances)
	if pre == nil || post == nil {
		return nil, false
	}
	return post.Sub(post, pre), true
}

// receiptGap spaces receipt reads to about eight a second, within a free RPC plan.
const receiptGap = 120 * time.Millisecond

// turn reserves the next read and returns how long to wait for it.
func (c *receiptCache) turn() time.Duration {
	c.Lock()
	defer c.Unlock()
	now := time.Now()
	if c.next.Before(now) {
		c.next = now
	}
	wait := c.next.Sub(now)
	c.next = c.next.Add(receiptGap)
	return wait
}

// warm reads receipts side by side. Failed reads are left for a second attempt.
func (s *Service) warm(ctx context.Context, rows []*rpc.TransactionSignature) {
	var wg sync.WaitGroup
	for _, r := range rows {
		if r.Err == nil && r.BlockTime != nil {
			wg.Go(func() { _, _ = s.readReceipt(ctx, r.Signature) })
		}
	}
	wg.Wait()
}

// A finalized signature is immutable. Keep a small cache across polling intervals.
type receiptCache struct {
	sync.Mutex
	next    time.Time
	group   flight.Group[solana.Signature, *rpc.GetTransactionResult]
	entries map[solana.Signature]*rpc.GetTransactionResult
}

func (s *Service) readReceipt(ctx context.Context, sig solana.Signature) (*rpc.GetTransactionResult, error) {
	return s.history.read(ctx, sig, func(ctx context.Context) (*rpc.GetTransactionResult, error) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(s.history.turn()):
		}
		version := uint64(0)
		return s.RPC.GetTransaction(ctx, sig, &rpc.GetTransactionOpts{Commitment: rpc.CommitmentFinalized, Encoding: solana.EncodingBase64, MaxSupportedTransactionVersion: &version})
	})
}

func (c *receiptCache) read(ctx context.Context, sig solana.Signature, fetch func(context.Context) (*rpc.GetTransactionResult, error)) (*rpc.GetTransactionResult, error) {
	lookup := func() *rpc.GetTransactionResult { c.Lock(); defer c.Unlock(); return c.entries[sig] }
	if v := lookup(); v != nil {
		return v, nil
	}
	return c.group.Do(ctx, sig, func(ctx context.Context) (*rpc.GetTransactionResult, error) {
		if v := lookup(); v != nil {
			return v, nil
		}
		v, e := fetch(ctx)
		if e == nil && v != nil && ctx.Err() == nil {
			c.Lock()
			defer c.Unlock()
			if c.entries == nil || len(c.entries) >= 256 {
				c.entries = make(map[solana.Signature]*rpc.GetTransactionResult)
			}
			c.entries[sig] = v
		}
		return v, e
	})
}

// Recent returns up to twelve signatures per venue, newest venue first.
func (s *Service) Recent(ctx context.Context, m Market) (History, error) {
	h := History{Fills: []Fill{}, Complete: true, AsOf: time.Now().Unix()}
	pool, e := m.Pool()
	if e != nil {
		return h, e
	}
	p, e := s.DBC.GetPool(ctx, pool)
	if e != nil {
		return h, e
	}
	venues := [][3]solana.PublicKey{{pool, p.BaseVault, p.QuoteVault}}
	if p.IsMigrated != 0 {
		dest, e := helpers.FindDammV2PoolPDA(solana.MustPublicKeyFromBase58(dammConfig), m.Mint, m.quote())
		if e != nil {
			return h, e
		}
		row := [3]solana.PublicKey{dest}
		for i, k := range []solana.PublicKey{m.Mint, m.quote()} {
			row[i+1], _, e = solana.FindProgramAddress([][]byte{[]byte("token_vault"), k[:], dest[:]}, solana.MustPublicKeyFromBase58(common.DammV2ProgramID))
			if e != nil {
				return h, e
			}
		}
		venues = append([][3]solana.PublicKey{row}, venues...)
	}
	limit := 12
	scale := m.quoteScale()
	for _, venue := range venues {
		rows, e := s.RPC.GetSignaturesForAddressWithOpts(ctx, venue[0], &rpc.GetSignaturesForAddressOpts{Limit: &limit, Commitment: rpc.CommitmentFinalized})
		if e != nil {
			return h, e
		}
		if len(rows) == 0 {
			return h, errors.New("no indexed pool transactions")
		}
		if len(rows) == limit && (rows[limit-1].BlockTime == nil || int64(*rows[limit-1].BlockTime) > h.AsOf-86400) {
			h.Complete = false
		}
		s.warm(ctx, rows)
		for _, r := range rows {
			if ctx.Err() != nil {
				h.Complete = false
				return h, nil
			}
			if r.Err != nil {
				continue
			}
			if r.BlockTime == nil {
				h.Complete = false
				continue
			}
			v, e := s.readReceipt(ctx, r.Signature)
			if e != nil || v == nil || v.Meta == nil || v.Transaction == nil {
				h.Complete = false
				continue
			}
			tx, e := v.Transaction.GetTransaction()
			if e != nil {
				h.Complete = false
				continue
			}
			keys := append(tx.Message.AccountKeys, v.Meta.LoadedAddresses.Writable...)
			keys = append(keys, v.Meta.LoadedAddresses.ReadOnly...)
			// A launch creates both vaults, so a bundled first buy has no earlier
			// balances. The whole supply starts in the curve's base vault.
			born := venue[0] == pool && vaultBalance(v.Meta.PreTokenBalances, keys, venue[1], m.Mint) == nil
			base, ok := vaultChange(v.Meta, keys, venue[1], m.Mint)
			if born {
				if base = vaultBalance(v.Meta.PostTokenBalances, keys, venue[1], m.Mint); base != nil {
					base.Sub(base, big.NewInt(supply))
				}
				ok = base != nil
			}
			if !ok || base.Sign() == 0 {
				continue
			}
			quote, ok := vaultChange(v.Meta, keys, venue[2], m.quote())
			if born {
				quote = vaultBalance(v.Meta.PostTokenBalances, keys, venue[2], m.quote())
				ok = quote != nil
			}
			if !ok || base.Sign()*quote.Sign() != -1 {
				continue
			}
			side := "buy"
			if base.Sign() > 0 {
				side = "sell"
			}
			b := new(big.Rat).SetFrac(base.Abs(base), big.NewInt(1000000))
			q := new(big.Rat).SetFrac(quote.Abs(quote), big.NewInt(scale))
			venueName := "dbc"
			if venue[0] != pool {
				venueName = "damm"
			}
			price := new(big.Rat).Quo(q, b)
			reserve := vaultBalance(v.Meta.PostTokenBalances, keys, venue[1], m.Mint)
			h.Fills = append(h.Fills, Fill{Payer: keys[0].String(), Venue: venueName, Signature: r.Signature.String(), At: int64(*r.BlockTime), Side: side, Price: price.FloatString(16), Cap: fillCap(price, venueName, reserve), Quote: q.FloatString(len(strconv.FormatInt(scale, 10)) - 1), Base: b.FloatString(6)})
		}
	}
	return h, nil
}
