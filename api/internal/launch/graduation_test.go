package launch

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/MeteoraAg/dbc-go/common"
	"github.com/MeteoraAg/dbc-go/helpers"
	sdk "github.com/MeteoraAg/dbc-go/instructions"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/gagliardetto/solana-go/sysvar"
)

// TestGraduateTrial finishes the published Canon trial only. A completed buy is never repeated.
func TestGraduateTrial(t *testing.T) {
	dir := os.Getenv("CANON_GRADUATE_TRIAL")
	if dir == "" {
		t.Skip("explicit Devnet graduation required")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	s, err := Open(ctx, os.Getenv("SOLANA_RPC_URL"))
	check(t, err)
	defer s.Close()
	r := s.RPC
	var m Market
	data, err := os.ReadFile("../../testdata/devnet.json")
	check(t, err)
	check(t, json.Unmarshal(data, &m))
	pool, err := m.Pool()
	check(t, err)
	if pool.String() != "GXsJeuV2xps7MBdr9ee5wGGqbiyzAaAwwDe6oAcutpjT" {
		t.Fatal("wrong trial")
	}
	builder, err := solana.PrivateKeyFromSolanaKeygenFile(os.Getenv("SOLANA_KEYPAIR_PATH"))
	check(t, err)
	buyer := signer(t, dir, "buyer")
	if builder.PublicKey() != m.Builder || buyer.PublicKey().String() != "2KiGq47z3erbVyojKm8xFTDAtmA2EDNXFCUFbyskdSvq" {
		t.Fatal("wrong wallets")
	}
	cfg, err := s.Config(ctx, m)
	check(t, err)
	state, err := s.DBC.GetPool(ctx, pool)
	check(t, err)
	if state.IsMigrated != 0 {
		t.Fatal("already migrated, use read-only verification")
	}
	_, err = s.Inspect(ctx, m)
	check(t, err)
	first, second := signer(t, dir, "first-position"), signer(t, dir, "second-position")
	target, err := helpers.FindDammV2PoolPDA(solana.MustPublicKeyFromBase58(dammConfig), m.Mint, solana.WrappedSol)
	check(t, err)
	t.Log("DAMM", target, "position mints", first.PublicKey(), second.PublicKey())
	if state.QuoteReserve < cfg.MigrationQuoteThreshold {
		if state.QuoteReserve != 9_900_000 {
			t.Fatal("unexpected starting reserve")
		}
		clockInfo, err := r.GetAccountInfoWithOpts(ctx, solana.SysVarClockPubkey, &rpc.GetAccountInfoOpts{Commitment: rpc.CommitmentConfirmed})
		check(t, err)
		clock, err := sysvar.DecodeClock(clockInfo.Value.Data.GetBinary())
		check(t, err)
		const budget = 91_100_000
		q, err := s.DBC.SwapQuote(sdk.SwapQuoteParams{Pool: state, Config: cfg, CurrentSlot: clock.Slot, CurrentTimestamp: uint64(clock.UnixTimestamp), Direction: sdk.Buy, Mode: sdk.PartialFill, Amount: budget})
		check(t, err)
		t.Log("quote", q.AmountIn, q.AmountOut, q.TradingFee, q.ProtocolFee)
		if q.AmountIn > budget || q.AmountOut == 0 || q.AmountIn-q.TradingFee-q.ProtocolFee != threshold-state.QuoteReserve {
			t.Fatal("invalid graduation quote")
		}
		bal, err := r.GetBalance(ctx, buyer.PublicKey(), rpc.CommitmentConfirmed)
		check(t, err)
		rent, err := r.GetMinimumBalanceForRentExemption(ctx, 165, rpc.CommitmentConfirmed)
		check(t, err)
		required := uint64(budget) + rent + 5_000
		if bal.Value < required {
			send(t, ctx, r, "fund buyer", []solana.Instruction{system.NewTransferInstruction(required-bal.Value, m.Builder, buyer.PublicKey()).Build()}, builder)
		}
		ix, err := s.DBC.Swap(ctx, sdk.SwapParams{Pool: pool, Payer: buyer.PublicKey(), Direction: sdk.Buy, Mode: sdk.PartialFill, AmountIn: budget, MinOut: q.AmountOut})
		check(t, err)
		meta := send(t, ctx, r, "complete curve", ix, buyer)
		after, err := s.DBC.GetPool(ctx, pool)
		check(t, err)
		if meta.PreBalances[0]-meta.PostBalances[0] != q.AmountIn+meta.Fee || state.BaseReserve-after.BaseReserve != q.AmountOut || after.SqrtPrice != q.NextSqrtPrice || after.QuoteReserve != threshold || after.ProtocolQuoteFee-state.ProtocolQuoteFee != q.ProtocolFee || after.CreatorQuoteFee+after.PartnerQuoteFee != q.TradingFee {
			t.Fatalf("execution mismatch: reserve %d, output %d", after.QuoteReserve, state.BaseReserve-after.BaseReserve)
		}
		t.Log("exact fill verified", after.QuoteReserve, after.CreatorQuoteFee, after.PartnerQuoteFee)
	}
	ix, err := s.DBC.MigrateToDammV2(ctx, sdk.MigrateToDammV2Params{Pool: pool, Payer: m.Builder, FirstPositionMint: first.PublicKey(), SecondPositionMint: second.PublicKey()})
	check(t, err)
	if ix[1].Accounts()[4].PublicKey != target {
		t.Fatal("wrong destination")
	}
	send(t, ctx, r, "migration", ix, builder, first, second)
	migrated, err := s.DBC.GetPool(ctx, pool)
	check(t, err)
	if migrated.IsMigrated == 0 {
		t.Fatal("migration flag missing")
	}
	dest, err := r.GetAccountInfoWithOpts(ctx, target, &rpc.GetAccountInfoOpts{Commitment: rpc.CommitmentConfirmed})
	check(t, err)
	if dest.Value.Owner.String() != common.DammV2ProgramID {
		t.Fatal("wrong DAMM owner")
	}
	for _, i := range []int{6, 7, 9, 10} {
		t.Log(i, ix[1].Accounts()[i].PublicKey)
	}
}
