package launch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	sdk "github.com/MeteoraAg/dbc-go/instructions"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/gagliardetto/solana-go/sysvar"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Persist dedicated Devnet signers outside the checkout for recovery after interruption.
func signer(t *testing.T, dir, role string) solana.PrivateKey {
	t.Helper()
	path := filepath.Join(dir, role+".json")
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		k := solana.NewWallet().PrivateKey
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		check(t, err)
		var key [64]uint8
		copy(key[:], k)
		check(t, json.NewEncoder(f).Encode(key))
		check(t, f.Close())
	}
	k, err := solana.PrivateKeyFromSolanaKeygenFile(path)
	check(t, err)
	return k
}

func send(t *testing.T, ctx context.Context, r *rpc.Client, label string, ix []solana.Instruction, keys ...solana.PrivateKey) *rpc.TransactionMeta {
	t.Helper()
	hash, err := r.GetLatestBlockhash(ctx, rpc.CommitmentConfirmed)
	check(t, err)
	tx, err := solana.NewTransaction(ix, hash.Value.Blockhash, solana.TransactionPayer(keys[0].PublicKey()))
	check(t, err)
	_, err = tx.Sign(func(pub solana.PublicKey) *solana.PrivateKey {
		for i := range keys {
			if keys[i].PublicKey() == pub {
				return &keys[i]
			}
		}
		return nil
	})
	check(t, err)
	t.Log(label, tx.Signatures[0])
	sig, err := r.SendTransactionWithOpts(ctx, tx, rpc.TransactionOpts{PreflightCommitment: rpc.CommitmentConfirmed})
	check(t, err)
	for {
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(time.Second):
		}
		result, err := r.GetTransaction(ctx, sig, &rpc.GetTransactionOpts{Encoding: solana.EncodingBase64, Commitment: rpc.CommitmentConfirmed})
		if errors.Is(err, rpc.ErrNotFound) {
			continue
		}
		check(t, err)
		if result.Meta == nil || result.Meta.Err != nil {
			t.Fatalf("%s transaction failed", label)
		}
		t.Log(label, "slot", result.Slot, "network fee", result.Meta.Fee)
		return result.Meta
	}
}

// TestDevnetSeedProjects opens extra Canon v1 pools. It creates config and pool accounts only.
func TestDevnetSeedProjects(t *testing.T) {
	if os.Getenv("CANON_SEED_PROJECTS") == "" {
		t.Skip("set CANON_SEED_PROJECTS=1 to launch extra Devnet pools")
	}
	dir := os.Getenv("CANON_DEVNET_RUN")
	if !filepath.IsAbs(dir) {
		t.Fatal("set CANON_DEVNET_RUN to an absolute private directory outside the repo")
	}
	check(t, os.MkdirAll(dir, 0700))
	info, err := os.Stat(dir)
	check(t, err)
	if info.Mode().Perm()&0077 != 0 {
		t.Fatal("run directory must be private")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)
	defer cancel()
	s, err := Open(ctx, os.Getenv("SOLANA_RPC_URL"))
	check(t, err)
	defer s.Close()
	builder, err := solana.PrivateKeyFromSolanaKeygenFile(os.Getenv("SOLANA_KEYPAIR_PATH"))
	check(t, err)
	artist := signer(t, dir, "artist")
	works := []struct{ Name, Symbol string }{{"Field Notes", "NOTES"}, {"Night Proof", "PROOF"}}
	listed := make([]Market, 0, len(works))
	for i, work := range works {
		config := signer(t, dir, fmt.Sprintf("work-%d-config", i))
		mint := signer(t, dir, fmt.Sprintf("work-%d-mint", i))
		m := Market{Builder: builder.PublicKey(), Artist: artist.PublicKey(), Config: config.PublicKey(), Mint: mint.PublicKey()}
		pool, err := m.Pool()
		check(t, err)
		account, err := s.RPC.GetAccountInfoWithOpts(ctx, m.Config, &rpc.GetAccountInfoOpts{Commitment: rpc.CommitmentConfirmed})
		if err != nil && !errors.Is(err, rpc.ErrNotFound) {
			check(t, err)
		}
		if account == nil || account.Value == nil {
			ix, err := s.ConfigInstructions(ctx, m)
			check(t, err)
			send(t, ctx, s.RPC, "config "+work.Symbol, ix, builder, config)
		}
		account, err = s.RPC.GetAccountInfoWithOpts(ctx, pool, &rpc.GetAccountInfoOpts{Commitment: rpc.CommitmentConfirmed})
		if err != nil && !errors.Is(err, rpc.ErrNotFound) {
			check(t, err)
		}
		if account == nil || account.Value == nil {
			ix, err := s.PoolInstructions(ctx, m, work.Name, work.Symbol, "")
			check(t, err)
			send(t, ctx, s.RPC, "pool "+work.Symbol, ix, builder, mint)
		}
		v, err := s.Inspect(ctx, m)
		check(t, err)
		if v.Name != work.Name || v.Symbol != work.Symbol {
			t.Fatalf("metadata mismatch for %s", work.Symbol)
		}
		t.Log("listed", work.Symbol, "pool", pool, "mint", m.Mint, "config", m.Config, "artist", m.Artist)
		listed = append(listed, m)
	}
	encoded, err := json.MarshalIndent(listed, "", "  ")
	check(t, err)
	t.Log("catalog entries\n" + string(encoded))
}

// TestDevnetLaunch spends test SOL only with explicit opt-in and a fresh run directory.
func TestDevnetLaunch(t *testing.T) {
	dir := os.Getenv("CANON_DEVNET_RUN")
	if dir == "" {
		t.Skip("set CANON_DEVNET_RUN to a private directory outside the repo")
	}
	if !filepath.IsAbs(dir) {
		t.Fatal("use an absolute path")
	}
	check(t, os.MkdirAll(dir, 0700))
	info, err := os.Stat(dir)
	check(t, err)
	if info.Mode().Perm()&0077 != 0 {
		t.Fatal("run directory must be private")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)
	defer cancel()
	s, err := Open(ctx, os.Getenv("SOLANA_RPC_URL"))
	check(t, err)
	defer s.Close()
	r := s.RPC
	builder, err := solana.PrivateKeyFromSolanaKeygenFile(os.Getenv("SOLANA_KEYPAIR_PATH"))
	check(t, err)
	artist, buyer := signer(t, dir, "artist"), signer(t, dir, "buyer")
	config, mint := signer(t, dir, "config"), signer(t, dir, "mint")
	m := Market{Builder: builder.PublicKey(), Artist: artist.PublicKey(), Config: config.PublicKey(), Mint: mint.PublicKey()}
	pool, err := m.Pool()
	check(t, err)
	t.Log("builder", m.Builder, "artist", m.Artist, "buyer", buyer.PublicKey())
	t.Log("config", m.Config, "mint", m.Mint, "pool", pool)
	exists := func(k solana.PublicKey) bool {
		a, err := r.GetAccountInfoWithOpts(ctx, k, &rpc.GetAccountInfoOpts{Commitment: rpc.CommitmentConfirmed})
		if errors.Is(err, rpc.ErrNotFound) {
			return false
		}
		check(t, err)
		return a.Value != nil
	}
	if !exists(m.Config) {
		ix, err := s.ConfigInstructions(ctx, m)
		check(t, err)
		send(t, ctx, r, "config", ix, builder, config)
	}
	cfg, err := s.DBC.GetPoolConfig(ctx, m.Config)
	check(t, err)
	t.Logf("supply %d swap base %d migration base %d migrated fee %d, mode %d, dynamic %d", cfg.PreMigrationTokenSupply, cfg.SwapBaseAmount, cfg.MigrationBaseThreshold, cfg.MigratedPoolFeeBps, cfg.MigratedCollectFeeMode, cfg.MigratedDynamicFee)
	check(t, checkConfig(cfg, m.Artist))
	if !exists(pool) {
		ix, err := s.PoolInstructions(ctx, m, "Canon Devnet Trial", "CANON", "")
		check(t, err)
		send(t, ctx, r, "pool", ix, builder, mint)
	}
	v, err := s.Inspect(ctx, m)
	check(t, err)
	if v.Name != "Canon Devnet Trial" || v.Symbol != "CANON" || v.URI != "" {
		t.Fatal("wrong metadata")
	}
	t.Log("verified mint, immutable metadata, vaults and configured 80/20 permanent locks at slot", v.Slot)
	const spend = 10_000_000
	ata, _, err := solana.FindAssociatedTokenAddress(buyer.PublicKey(), m.Mint)
	check(t, err)
	if v.Pool.QuoteReserve == 0 {
		if exists(ata) {
			t.Fatal("buyer already traded, refusing replay")
		}
		var funds []solana.Instruction
		for _, p := range []struct {
			key    solana.PublicKey
			amount uint64
		}{{buyer.PublicKey(), 15_000_000}, {m.Artist, 6_000_000}} {
			if !exists(p.key) {
				funds = append(funds, system.NewTransferInstruction(p.amount, m.Builder, p.key).Build())
			}
		}
		if len(funds) > 0 {
			send(t, ctx, r, "fund", funds, builder)
		}
		a, err := r.GetAccountInfoWithOpts(ctx, solana.SysVarClockPubkey, &rpc.GetAccountInfoOpts{Commitment: rpc.CommitmentConfirmed})
		check(t, err)
		clock, err := sysvar.DecodeClock(a.Value.Data.GetBinary())
		check(t, err)
		q, err := s.DBC.SwapQuote(sdk.SwapQuoteParams{Pool: v.Pool, Config: cfg, CurrentSlot: clock.Slot, CurrentTimestamp: uint64(clock.UnixTimestamp), Direction: sdk.Buy, Mode: sdk.ExactIn, Amount: spend, SlippageBps: 50})
		check(t, err)
		t.Logf("quoted input %d output %d minimum %d distributable %d protocol %d", q.AmountIn, q.AmountOut, q.MinimumAmountOut, q.TradingFee, q.ProtocolFee)
		if q.AmountIn != spend || q.MinimumAmountOut == 0 || q.TradingFee != 80000 || q.ProtocolFee != 20000 {
			t.Fatal("unexpected fees")
		}
		ix, err := s.DBC.Swap(ctx, sdk.SwapParams{Pool: pool, Payer: buyer.PublicKey(), Direction: sdk.Buy, Mode: sdk.ExactIn, AmountIn: spend, MinOut: q.MinimumAmountOut})
		check(t, err)
		meta := send(t, ctx, r, "buy", ix, buyer)
		acct, err := r.GetAccountInfoWithOpts(ctx, ata, &rpc.GetAccountInfoOpts{Commitment: rpc.CommitmentConfirmed})
		check(t, err)
		if meta.PreBalances[0]-meta.PostBalances[0] != spend+meta.Fee+acct.Value.Lamports {
			t.Fatal("buyer SOL mismatch")
		}
		bal, err := r.GetTokenAccountBalance(ctx, ata, rpc.CommitmentConfirmed)
		check(t, err)
		p, err := s.DBC.GetPool(ctx, pool)
		check(t, err)
		if bal.Value.Amount != fmt.Sprint(q.AmountOut) || p.SqrtPrice != q.NextSqrtPrice || p.BaseReserve+q.AmountOut != supply {
			t.Fatal("output or price differs")
		}
		t.Log("actual base units", bal.Value.Amount, "rent", acct.Value.Lamports)
	}
	verifyFees(t, ctx, s, pool, builder, artist)
}

func verifyFees(t *testing.T, ctx context.Context, s *Service, pool solana.PublicKey, builder, artist solana.PrivateKey) {
	t.Helper()
	p, err := s.DBC.GetPool(ctx, pool)
	check(t, err)
	t.Log("quote reserve", p.QuoteReserve, "protocol", p.ProtocolQuoteFee, "builder", p.CreatorQuoteFee, "artist", p.PartnerQuoteFee, "metrics", p.Metrics)
	if p.QuoteReserve != 9900000 || p.ProtocolQuoteFee != 20000 || p.CreatorQuoteFee != 64000 || p.PartnerQuoteFee != 16000 {
		t.Fatal("unexpected fee balances or already claimed")
	}
	for i, k := range []solana.PrivateKey{builder, artist} {
		claim := s.DBC.ClaimCreatorTradingFee
		label, amount := "builder", uint64(64000)
		if i == 1 {
			claim = s.DBC.ClaimPartnerTradingFee
			label, amount = "artist", 16000
		}
		_, err := claim(ctx, sdk.ClaimTradingFeeParams{Pool: pool, Claimer: []solana.PrivateKey{artist, builder}[i].PublicKey(), MaxQuoteAmount: amount})
		if err == nil {
			t.Fatal("wrong role accepted")
		}
		ix, err := claim(ctx, sdk.ClaimTradingFeeParams{Pool: pool, Claimer: k.PublicKey(), MaxQuoteAmount: amount})
		check(t, err)
		meta := send(t, ctx, s.RPC, label, ix, k)
		ata, _, err := solana.FindAssociatedTokenAddress(k.PublicKey(), p.BaseMint)
		check(t, err)
		acct, err := s.RPC.GetAccountInfoWithOpts(ctx, ata, &rpc.GetAccountInfoOpts{Commitment: rpc.CommitmentConfirmed})
		check(t, err)
		if meta.PostBalances[0]+meta.Fee+acct.Value.Lamports != meta.PreBalances[0]+amount {
			t.Fatalf("%s payout mismatch", label)
		}
		after, err := s.DBC.GetPool(ctx, pool)
		check(t, err)
		if after.CreatorQuoteFee != 0 || after.PartnerQuoteFee != uint64(16000*(1-i)) || after.Metrics != p.Metrics || after.ProtocolQuoteFee != 20000 {
			t.Fatal("claim reconciliation failed")
		}
		t.Log(label, "payout", amount, "ATA rent", acct.Value.Lamports)
	}
}
