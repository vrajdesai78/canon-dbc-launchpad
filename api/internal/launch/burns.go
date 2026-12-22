package launch

import (
	"context"
	"encoding/binary"
	"errors"
	"math/big"
	"slices"
	"sync"

	"github.com/MeteoraAg/dbc-go/helpers"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

// Treasury is the only wallet that can claim Canon's share of trading fees.
func Treasury() solana.PublicKey { return treasury }

// Burn is a finalized treasury claim that burned quote tokens in the same
// transaction. Amounts are raw quote units.
type Burn struct {
	Signature solana.Signature `json:"signature"`
	Source    string           `json:"source"` // dbc or damm
	Gross     uint64           `json:"claimedUnits,string"`
	Burned    uint64           `json:"burnedUnits,string"`
	Slot      uint64           `json:"slot,string"`
	At        int64            `json:"at"`
}

// burnLog keeps burns by child mint, and the signatures already read.
type burnLog struct {
	sync.RWMutex
	byMint map[solana.PublicKey][]Burn
	read   map[solana.Signature]bool
}

const (
	burnPage  = 25 // Signatures listed per parent on each pass.
	keptBurns = 50 // Newest burns kept per market.
)

// Burns returns a market's finalized burns, newest first.
func (s *Service) Burns(mint solana.PublicKey) []Burn {
	s.burned.RLock()
	defer s.burned.RUnlock()
	return slices.Clone(s.burned.byMint[mint])
}

// RefreshBurns reads new treasury claims for every listed parent. The record
// comes from the chain, so it includes claims made outside the keeper.
func (s *Service) RefreshBurns(ctx context.Context) error {
	markets, err := s.Markets()
	if err != nil {
		return err
	}
	for _, p := range listedParents {
		rows := slices.DeleteFunc(slices.Clone(markets), func(m Market) bool { return m.QuoteMint != p.Mint })
		err = errors.Join(err, s.readBurns(ctx, p.Mint, rows))
	}
	return err
}

func (s *Service) readBurns(ctx context.Context, quote solana.PublicKey, markets []Market) error {
	account, _, err := solana.FindAssociatedTokenAddress(treasury, quote)
	if err != nil {
		return err
	}
	pools := map[solana.PublicKey]Market{}
	for _, m := range markets {
		curve, err := m.Pool()
		if err != nil {
			return err
		}
		damm, err := helpers.FindDammV2PoolPDA(solana.MustPublicKeyFromBase58(dammConfig), m.Mint, m.quote())
		if err != nil {
			return err
		}
		pools[curve], pools[damm] = m, m
	}
	limit := burnPage
	rows, err := s.RPC.GetSignaturesForAddressWithOpts(ctx, account, &rpc.GetSignaturesForAddressOpts{Limit: &limit, Commitment: rpc.CommitmentFinalized})
	if err != nil {
		return err
	}
	for _, row := range rows {
		s.burned.RLock()
		seen := s.burned.read[row.Signature]
		s.burned.RUnlock()
		if seen || row.Err != nil {
			continue
		}
		receipt, err := s.readReceipt(ctx, row.Signature)
		if err != nil {
			return err
		}
		if receipt == nil || receipt.Meta == nil || receipt.Transaction == nil {
			return errors.New("incomplete burn receipt")
		}
		tx, err := receipt.Transaction.GetTransaction()
		if err != nil {
			return err
		}
		m, b, ok := parseBurn(tx, receipt.Meta, account, quote, pools)
		b.Signature, b.Slot = row.Signature, receipt.Slot
		if receipt.BlockTime != nil {
			b.At = int64(*receipt.BlockTime)
		}
		s.burned.record(row.Signature, m.Mint, b, ok)
	}
	return nil
}

func (l *burnLog) record(sig solana.Signature, mint solana.PublicKey, b Burn, burned bool) {
	l.Lock()
	defer l.Unlock()
	if l.read == nil || len(l.read) >= 8192 {
		l.read = map[solana.Signature]bool{}
	}
	l.read[sig] = true
	if !burned {
		return
	}
	if l.byMint == nil {
		l.byMint = map[solana.PublicKey][]Burn{}
	}
	rows := l.byMint[mint]
	if slices.ContainsFunc(rows, func(x Burn) bool { return x.Signature == sig }) {
		return
	}
	rows = append(rows, b)
	slices.SortFunc(rows, func(a, b Burn) int {
		if a.Slot > b.Slot {
			return -1
		}
		return 1
	})
	l.byMint[mint] = rows[:min(len(rows), keptBurns)]
}

// parseBurn accepts a transaction that burns from the treasury's own account
// and touches exactly one Canon pool. The gross claim is what the account
// gained plus what was burned.
func parseBurn(tx *solana.Transaction, meta *rpc.TransactionMeta, account, quote solana.PublicKey, pools map[solana.PublicKey]Market) (Market, Burn, bool) {
	var b Burn
	var market Market
	if meta.Err != nil {
		return market, b, false
	}
	keys := tx.Message.AccountKeys
	key := func(i uint16) solana.PublicKey {
		if int(i) >= len(keys) {
			return solana.PublicKey{}
		}
		return keys[i]
	}
	for _, ix := range tx.Message.Instructions {
		const burnChecked = 15
		if key(ix.ProgramIDIndex) == solana.TokenProgramID && len(ix.Data) == 10 && ix.Data[0] == burnChecked && len(ix.Accounts) >= 3 &&
			key(ix.Accounts[0]) == account && key(ix.Accounts[1]) == quote && key(ix.Accounts[2]) == treasury {
			b.Burned += binary.LittleEndian.Uint64(ix.Data[1:9])
		}
	}
	matches := 0
	for _, k := range keys {
		if m, ok := pools[k]; ok {
			matches++
			market, b.Source = m, "damm"
			if curve, err := m.Pool(); err == nil && curve == k {
				b.Source = "dbc"
			}
		}
	}
	if b.Burned == 0 || matches != 1 {
		return Market{}, Burn{}, false
	}
	held := func(rows []rpc.TokenBalance) *big.Int {
		if v := vaultBalance(rows, keys, account, quote); v != nil {
			return v
		}
		return new(big.Int) // The first claim creates the account.
	}
	gross := new(big.Int).Sub(held(meta.PostTokenBalances), held(meta.PreTokenBalances))
	gross.Add(gross, new(big.Int).SetUint64(b.Burned))
	if !gross.IsUint64() || gross.Uint64() < b.Burned {
		return Market{}, Burn{}, false
	}
	b.Gross = gross.Uint64()
	return market, b, true
}
