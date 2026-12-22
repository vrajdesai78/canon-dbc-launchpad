package launch

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"net"
	"slices"
	"strconv"
	"strings"
	"time"

	sdk "github.com/MeteoraAg/dbc-go/instructions"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/token"
	"github.com/gagliardetto/solana-go/rpc"
)

// Invalid describes a public validation failure without exposing endpoint credentials.
type Invalid string

func (e Invalid) Error() string { return string(e) }

// ErrNoFees means a claim or trade would pay nothing.
const ErrNoFees = Invalid("no fees or output available")

// Order uses raw input units, or desired output units for exactOut.
type Order struct {
	Mint, Wallet                  solana.PublicKey
	Side, Mode, Amount, Migration string
	SlippageBps                   *uint16
	// Budget caps the initial exact-output DAMM simulation.
	Budget string
}

// Claim names one fee source and one beneficiary. No receiver override.
type Claim struct {
	Mint, Wallet            solana.PublicKey
	Role, Source, Migration string
}

// Preview reports amounts in raw mint units. Network costs are lamports. LP and protocol fees use quote units.
type Preview struct {
	Requested uint64           `json:"requestedAmount,string,omitempty"`
	Impact    *uint64          `json:"priceImpactBps,omitempty"`
	QuoteMint solana.PublicKey `json:"quoteMint"`
	Burn      uint64           `json:"burnUnits,string,omitempty"`
	Network   string           `json:"network"`
	Venue     string           `json:"venue"`
	Pool      solana.PublicKey `json:"pool"`
	Wallet    solana.PublicKey `json:"wallet"`
	Mint      solana.PublicKey `json:"mint"`
	Side      string           `json:"side"`
	Mode      string           `json:"mode,omitempty"`
	In        uint64           `json:"amountIn,string"`
	Out       uint64           `json:"amountOut,string"`
	Min       uint64           `json:"minimumAmountOut,string,omitempty"`
	Max       uint64           `json:"maximumAmountIn,string,omitempty"`
	LP        uint64           `json:"distributableFeeLamports,string"`
	Protocol  uint64           `json:"protocolFeeLamports,string"`
	Fee       uint64           `json:"networkFeeLamports,string"`
	Rent      uint64           `json:"ataRentLamports,string"`
	Slot      uint64           `json:"slot,string"`
}

// Prepared is a simulated wallet-only transaction. The API never signs or broadcasts it.
type Prepared struct {
	Quote       Preview            `json:"quote"`
	Transaction string             `json:"unsignedTransaction"`
	Height      uint64             `json:"lastValidBlockHeight,string"`
	Signers     []solana.PublicKey `json:"signers"`
}

func amount(text string) (uint64, error) {
	n, err := strconv.ParseUint(text, 10, 64)
	if err != nil || n == 0 || strconv.FormatUint(n, 10) != text {
		return 0, Invalid("expected positive integer base units")
	}
	return n, nil
}

func (s *Service) market(ctx context.Context, mint, wallet solana.PublicKey) (Market, Snapshot, error) {
	if wallet.IsZero() || !wallet.IsOnCurve() {
		return Market{}, Snapshot{}, Invalid("invalid wallet")
	}
	return s.lookupMarket(ctx, mint)
}
func (s *Service) lookupMarket(ctx context.Context, mint solana.PublicKey) (Market, Snapshot, error) {
	m, err := s.Find(ctx, mint)
	if err != nil {
		return Market{}, Snapshot{}, err
	}
	v, err := s.Inspect(ctx, m)
	return m, v, err
}

func (s *Service) positions(ctx context.Context, m Market, signature string) (LockProof, error) {
	var sig solana.Signature
	var err error
	if signature == "" {
		sig, err = s.Migration(ctx, m)
		if err != nil {
			return LockProof{}, err
		}
	} else if sig, err = solana.SignatureFromBase58(signature); err != nil {
		return LockProof{}, Invalid("invalid migration signature")
	}
	proof, err := s.VerifyLocks(ctx, m, sig)
	var network net.Error
	if errors.As(err, &network) && ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return LockProof{}, ctx.Err()
		case <-time.After(350 * time.Millisecond):
		}
		proof, err = s.VerifyLocks(ctx, m, sig)
		if errors.As(err, &network) {
			return LockProof{}, err
		}
	}
	if err != nil {
		return LockProof{}, Invalid("migration or position verification failed")
	}
	return proof, nil
}

// Prepare validates an order against live pool state and simulates the protected swap.
func (s *Service) Prepare(ctx context.Context, o Order) (Prepared, error) {
	if o.Wallet.IsZero() || !o.Wallet.IsOnCurve() {
		return Prepared{}, Invalid("invalid wallet")
	}
	return s.prepare(ctx, o, false)
}

// Estimate returns a wallet-independent curve quote without any transaction fields.
func (s *Service) Estimate(ctx context.Context, o Order) (map[string]any, error) {
	if !o.Wallet.IsZero() {
		return nil, Invalid("public estimates do not accept wallets")
	}
	p, err := s.prepare(ctx, o, true)
	if err != nil {
		return nil, err
	}
	q := p.Quote
	raw := func(n uint64) string { return strconv.FormatUint(n, 10) }
	fields := map[string]any{"network": q.Network, "venue": q.Venue, "mint": q.Mint, "quoteMint": q.QuoteMint, "pool": q.Pool, "slot": raw(q.Slot), "requestedAmount": raw(q.Requested), "side": q.Side, "mode": q.Mode, "amountIn": raw(q.In), "amountOut": raw(q.Out), "priceImpactBps": q.Impact}
	if q.Mode == "exactOut" {
		fields["maximumAmountIn"] = raw(q.Max)
	} else {
		fields["minimumAmountOut"] = raw(q.Min)
	}
	suffix := "Units"
	if q.QuoteMint == solana.WrappedSol {
		suffix = "Lamports"
	}
	fields["distributableFee"+suffix] = raw(q.LP)
	fields["protocolFee"+suffix] = raw(q.Protocol)
	return fields, nil
}

// Absolute deviation of quote per base from pre-trade Q64.64 spot, including fees.
func priceImpact(q Preview, sqrt *big.Int) *uint64 {
	if q.In == 0 || q.Out == 0 || sqrt.Sign() <= 0 {
		return nil
	}
	base, quote := q.In, q.Out
	if q.Side == "buy" {
		base, quote = quote, base
	}
	observed := new(big.Int).Lsh(new(big.Int).SetUint64(quote), 128)
	spot := new(big.Int).Mul(sqrt, sqrt)
	spot.Mul(spot, new(big.Int).SetUint64(base))
	diff := new(big.Int).Sub(observed, spot)
	diff.Abs(diff).Mul(diff, big.NewInt(10000)).Quo(diff, spot)
	if !diff.IsUint64() {
		return nil
	}
	n := diff.Uint64()
	return &n
}

func (s *Service) prepare(ctx context.Context, o Order, public bool) (Prepared, error) {
	var empty Prepared
	n, err := amount(o.Amount)
	if err != nil {
		return empty, err
	}
	bps := uint16(50)
	if o.SlippageBps != nil {
		bps = *o.SlippageBps
	}
	if bps > 1000 {
		return empty, Invalid("slippage must be 0–1000 bps")
	}
	dir := sdk.Buy
	if o.Side == "sell" {
		dir = sdk.Sell
	} else if o.Side != "buy" {
		return empty, Invalid("side must be buy or sell")
	}
	if o.Mode == "" {
		o.Mode = "exactIn"
	}
	mode, ok := map[string]sdk.SwapMode{"exactIn": sdk.ExactIn, "exactOut": sdk.ExactOut, "partialFill": sdk.PartialFill}[o.Mode]
	if !ok {
		return empty, Invalid("unsupported swap mode")
	}
	m, v, err := s.lookupMarket(ctx, o.Mint)
	if err != nil {
		return empty, err
	}
	pool, err := m.Pool()
	if err != nil {
		return empty, err
	}
	q := Preview{Requested: n, QuoteMint: m.quote(), Network: "devnet", Venue: "dbc", Pool: pool, Wallet: o.Wallet, Mint: o.Mint, Side: o.Side, Mode: o.Mode}
	if v.Pool.IsMigrated != 0 {
		if public {
			return empty, Invalid("Connect for an exact DAMM quote")
		}
		proof, err := s.positions(ctx, m, o.Migration)
		if err != nil {
			return empty, err
		}
		q.Pool, q.Venue = proof.Pool, "damm"
		return s.dammTrade(ctx, q, o, mode, n, bps)
	}
	if o.Migration != "" || o.Budget != "" {
		return empty, Invalid("unexpected migration or budget for DBC")
	}
	if v.Pool.QuoteReserve >= v.Config.MigrationQuoteThreshold {
		return empty, Invalid("awaiting migration")
	}
	snapshot, err := s.DBC.GetSwapSnapshot(ctx, pool)
	if err != nil {
		return empty, err
	}
	quote, err := snapshot.Quote(sdk.QuoteRequest{Direction: dir, Mode: mode, Amount: n, SlippageBps: bps})
	switch {
	case errors.Is(err, sdk.ErrPoolCompleted):
		return empty, Invalid("awaiting migration")
	case err != nil || quote.AmountOut == 0 || (mode != sdk.ExactOut && quote.MinimumAmountOut == 0):
		return empty, Invalid("This amount is too small or larger than what is left on the curve. Try another amount or Partial fill.")
	}
	q.In, q.Out, q.Min, q.Max = quote.AmountIn, quote.AmountOut, quote.MinimumAmountOut, quote.MaximumAmountIn
	q.LP, q.Protocol = quote.TradingFee, quote.ProtocolFee
	q.Impact = priceImpact(q, v.Pool.SqrtPrice.BigInt())
	if public {
		q.Slot = snapshot.Slot()
		return Prepared{Quote: q}, nil
	}
	p := sdk.SwapParams{Payer: o.Wallet, Pool: pool, Direction: dir, Mode: mode, AmountIn: n, MinOut: q.Min}
	if mode == sdk.ExactOut {
		p.AmountIn = 0
		p.AmountOut = n
		p.MaxIn = q.Max
	}
	ix, err := s.DBC.SwapFromSnapshot(ctx, snapshot, p)
	if err != nil {
		return empty, err
	}
	return s.build(ctx, q, ix)
}

// PrepareClaim supports outstanding curve fees even after graduation.
func (s *Service) PrepareClaim(ctx context.Context, c Claim) (Prepared, error) {
	var empty Prepared
	m, v, err := s.market(ctx, c.Mint, c.Wallet)
	if err != nil {
		return empty, err
	}
	if c.Role == "treasury" && m.ParentSymbol() != "" {
		c.Role = "artist"
	}
	if !((c.Role == "builder" && c.Wallet == m.Builder) || (c.Role == "artist" && c.Wallet == m.Artist)) {
		return empty, Invalid("wallet does not match role")
	}
	pool, err := m.Pool()
	if err != nil {
		return empty, err
	}
	q := Preview{QuoteMint: m.quote(), Network: "devnet", Wallet: c.Wallet, Mint: m.Mint, Venue: c.Source, Side: "claim", Pool: pool}
	var ix []solana.Instruction
	switch c.Source {
	case "dbc":
		claim := s.DBC.ClaimCreatorTradingFee
		q.Out = v.Pool.CreatorQuoteFee
		if c.Role == "artist" {
			claim = s.DBC.ClaimPartnerTradingFee
			q.Out = v.Pool.PartnerQuoteFee
		}
		if q.Out == 0 {
			return empty, ErrNoFees
		}
		ix, err = claim(ctx, sdk.ClaimTradingFeeParams{Pool: pool, Claimer: c.Wallet, MaxQuoteAmount: q.Out})
	case "damm":
		if v.Pool.IsMigrated == 0 {
			return empty, Invalid("pool has not migrated")
		}
		proof, e := s.positions(ctx, m, c.Migration)
		if e != nil {
			return empty, e
		}
		pos := proof.Builder
		if c.Role == "artist" {
			pos = proof.Artist
		}
		q.Pool = proof.Pool
		ix, err = s.dammInstructions(ctx, q, &pos, 0, 0, 0)
	default:
		return empty, Invalid("source must be dbc or damm")
	}
	// The treasury signs a single claim-and-burn transaction. Simulate gross
	// receipts first because DAMM fees are accrued per position.
	if err == nil && m.ParentSymbol() != "" && c.Role == "artist" {
		gross, e := s.build(ctx, q, ix)
		if e != nil {
			return empty, e
		}
		q.Out = gross.Quote.Out
		q.Burn = q.Out / 2
		account, _, e := solana.FindAssociatedTokenAddress(c.Wallet, m.QuoteMint)
		if e != nil {
			return empty, e
		}
		if q.Burn > 0 {
			ix = append(ix, token.NewBurnCheckedInstruction(q.Burn, m.QuoteDecimals(), account, m.QuoteMint, c.Wallet, nil).Build())
		}
	}
	if err != nil {
		return empty, err
	}
	return s.build(ctx, q, ix)
}

func (s *Service) build(ctx context.Context, q Preview, ix []solana.Instruction) (Prepared, error) {
	h, err := s.RPC.GetLatestBlockhash(ctx, rpc.CommitmentConfirmed)
	if err != nil {
		return Prepared{}, err
	}
	tx, err := solana.NewTransaction(ix, h.Value.Blockhash, solana.TransactionPayer(q.Wallet))
	if err != nil {
		return Prepared{}, err
	}
	if tx.Message.Header.NumRequiredSignatures != 1 || tx.Message.AccountKeys[0] != q.Wallet {
		return Prepared{}, errors.New("unexpected signer")
	}
	data, err := tx.ToBase64()
	if err != nil {
		return Prepared{}, err
	}
	result, err := s.simulate(ctx, tx, q)
	if err != nil {
		return Prepared{}, err
	}
	return Prepared{result, data, h.Value.LastValidBlockHeight, []solana.PublicKey{q.Wallet}}, nil
}

// Recheck replays the identical unsigned message and rejects changed wallet deltas.
func (s *Service) Recheck(ctx context.Context, p Prepared) error {
	tx, err := solana.TransactionFromBase64(p.Transaction)
	if err != nil {
		return err
	}
	_, err = s.simulate(ctx, tx, p.Quote)
	return err
}

// shortOfFunds recognises the token and system programs' own messages.
func shortOfFunds(logs []string) bool {
	return slices.ContainsFunc(logs, func(l string) bool {
		return strings.Contains(l, "Error: insufficient funds") || strings.Contains(l, "insufficient lamports")
	})
}

func (s *Service) simulate(ctx context.Context, tx *solana.Transaction, q Preview) (Preview, error) {
	ata, _, err := solana.FindAssociatedTokenAddress(q.Wallet, q.Mint)
	if err != nil {
		return q, err
	}
	index, err := tx.Message.GetAccountIndex(ata)
	if err != nil {
		return q, err
	}
	opts := &rpc.SimulateTransactionOpts{Commitment: rpc.CommitmentConfirmed}
	var prior []byte
	if q.Venue == "damm" && q.Side != "claim" {
		info, err := s.RPC.GetAccountInfoWithOpts(ctx, q.Pool, &rpc.GetAccountInfoOpts{Commitment: rpc.CommitmentConfirmed})
		if err != nil {
			return q, err
		}
		prior = info.Value.Data.GetBinary()
		opts.MinContextSlot = &info.Context.Slot
		opts.Accounts = &rpc.SimulateTransactionAccountsOpts{Encoding: solana.EncodingBase64, Addresses: []solana.PublicKey{q.Pool}}
	}
	res, err := s.RPC.SimulateTransactionWithOpts(ctx, tx, opts)
	if err != nil {
		return q, err
	}
	sim := res.Value
	if sim.Err != nil {
		if shortOfFunds(sim.Logs) {
			return q, Invalid("Not enough balance for this trade and its network costs.")
		}
		return q, Invalid("simulation failed, check funds, rent, slippage and pool state")
	}
	if sim.Fee == nil || len(sim.PreBalances) <= int(index) || len(sim.PostBalances) <= int(index) {
		return q, errors.New("missing simulation balances")
	}
	q.Slot = res.Context.Slot
	fee := *sim.Fee
	rent := sim.PostBalances[index] - sim.PreBalances[index]
	if sim.PostBalances[index] < sim.PreBalances[index] || sim.PostBalances[0] > math.MaxUint64-fee-rent {
		return q, errors.New("invalid balance delta")
	}
	before, after := sim.PreBalances[0], sim.PostBalances[0]+fee+rent
	balance := func(tokens []rpc.TokenBalance, mint solana.PublicKey) (uint64, error) {
		for _, b := range tokens {
			if b.AccountIndex == index && b.Mint == mint && b.UiTokenAmount != nil {
				return strconv.ParseUint(b.UiTokenAmount.Amount, 10, 64)
			}
		}
		return 0, errors.New("missing simulated token balance")
	}
	pre, err := balance(sim.PreTokenBalances, q.Mint)
	if err != nil && sim.PreBalances[index] != 0 {
		return q, err
	}
	post, err := balance(sim.PostTokenBalances, q.Mint)
	if err != nil {
		return q, err
	}
	if q.QuoteMint != solana.WrappedSol {
		account, _, e := solana.FindAssociatedTokenAddress(q.Wallet, q.QuoteMint)
		if e != nil {
			return q, e
		}
		index, e = tx.Message.GetAccountIndex(account)
		if e != nil || int(index) >= len(sim.PreBalances) || int(index) >= len(sim.PostBalances) {
			return q, errors.New("missing quote account")
		}
		if sim.PostBalances[index] < sim.PreBalances[index] {
			return q, errors.New("quote account closed")
		}
		rent += sim.PostBalances[index] - sim.PreBalances[index]
		if sim.PreBalances[0] != sim.PostBalances[0]+fee+rent {
			return q, errors.New("unexpected payer cost")
		}
		before, e = balance(sim.PreTokenBalances, q.QuoteMint)
		if e != nil && sim.PreBalances[index] != 0 {
			return q, e
		}
		after, e = balance(sim.PostTokenBalances, q.QuoteMint)
		if e != nil {
			return q, e
		}
	}
	var in, out uint64
	switch {
	case q.Side == "claim" && after >= before && pre == post:
		out = after - before + q.Burn
	case q.Side == "buy" && before > after && post > pre:
		in, out = before-after, post-pre
	case q.Side == "sell" && after > before && pre > post:
		in, out = pre-post, after-before
	default:
		return q, Invalid("unexpected wallet deltas")
	}
	if out == 0 {
		return q, ErrNoFees
	}
	if q.Out != 0 && (in != q.In || out != q.Out) {
		return q, Invalid("amounts changed, refresh quote")
	}
	if q.Fee != 0 && (fee != q.Fee || rent != q.Rent) {
		return q, Invalid("costs changed, refresh quote")
	}
	q.In, q.Out, q.Fee, q.Rent = in, out, fee, rent
	if prior != nil {
		if len(sim.Accounts) != 1 || sim.Accounts[0] == nil {
			return q, errors.New("missing DAMM account")
		}
		next := sim.Accounts[0].Data.GetBinary()
		if len(prior) != 1112 || len(next) != 1112 {
			return q, errors.New("unexpected DAMM layout")
		}
		if q.Impact == nil && q.Side != "claim" {
			q.Impact = priceImpact(q, liquidity(prior[456:472]))
		}
		lp := new(big.Int).Sub(liquidity(next[584:600]), liquidity(prior[584:600]))
		prev, now := binary.LittleEndian.Uint64(prior[608:616]), binary.LittleEndian.Uint64(next[608:616])
		if !lp.IsUint64() || now < prev || liquidity(prior[568:584]).Cmp(liquidity(next[568:584])) != 0 {
			return q, Invalid("unsupported fee denomination")
		}
		if q.LP != 0 && (q.LP != lp.Uint64() || q.Protocol != now-prev) {
			return q, Invalid("fees changed, refresh quote")
		}
		q.LP, q.Protocol = lp.Uint64(), now-prev
	}
	return q, nil
}

// MarshalJSON preserves native API names only for native quotes.
func (q Preview) MarshalJSON() ([]byte, error) {
	type wire Preview
	if _, ok := parentOf(q.QuoteMint); !ok {
		return json.Marshal(wire(q))
	}
	return json.Marshal(struct {
		wire
		NativeLP       *string `json:"distributableFeeLamports,omitempty"`
		NativeProtocol *string `json:"protocolFeeLamports,omitempty"`
		LPUnits        uint64  `json:"distributableFeeUnits,string"`
		ProtocolUnits  uint64  `json:"protocolFeeUnits,string"`
	}{wire: wire(q), LPUnits: q.LP, ProtocolUnits: q.Protocol})
}
