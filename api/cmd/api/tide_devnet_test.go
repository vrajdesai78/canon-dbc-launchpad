package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/MeteoraAg/dbc-go/common"
	sdk "github.com/MeteoraAg/dbc-go/instructions"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/vrajdesai78/canon/api/internal/launch"
)

// TestTideDevnet is a one-time, staged graduation of the approved TIDE mint.
// Each spending step records its signature before submission and refuses replay.
func TestTideDevnet(t *testing.T) {
	step := os.Getenv("CANON_TIDE_STEP")
	if step == "" {
		t.Skip("explicit TIDE trial step required")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	s, err := launch.Open(ctx, os.Getenv("SOLANA_RPC_URL"))
	require(t, err)
	defer s.Close()
	s.Studio, err = launch.OpenStudio("../../studio.local.json")
	require(t, err)
	h := handler(s)
	data, err := os.ReadFile("../../testdata/silver-tide.json")
	require(t, err)
	var req request
	require(t, json.Unmarshal(data, &req))
	m := req.Market
	if m.Mint.String() != "HCfvqQtAs7nrJ8BfaFNkaRqWMtiLiEn84qZYxB3mKL7A" || !s.Studio.Listed(m) {
		t.Fatal("wrong or unapproved deployment")
	}
	pool, err := m.Pool()
	require(t, err)
	state, err := s.Inspect(ctx, m)
	require(t, err)
	dir := os.Getenv("CANON_CREATOR_DIR")
	if !filepath.IsAbs(dir) && (step != "audit" || req.Migration == "") {
		t.Fatal("set the existing TIDE recovery directory")
	}
	file := func(name string) string { return filepath.Join(dir, "tide-"+name+".sig") }
	if req.Migration == "" && state.Pool.IsMigrated != 0 {
		raw, err := os.ReadFile(file("migrate"))
		require(t, err)
		req.Migration = string(raw)
	}
	var proof launch.LockProof
	if state.Pool.IsMigrated != 0 {
		exercise(t, h, "/v1/launch/locks", req, 200, &proof)
		t.Logf("finalized locks %+v", proof)
	}
	if step == "audit" {
		if proof.Total == "" {
			t.Fatal("missing proof")
		}
		a, err := s.RPC.GetMultipleAccountsWithOpts(ctx, []solana.PublicKey{proof.Pool, proof.Builder.Address, proof.Artist.Address}, &rpc.GetMultipleAccountsOpts{Encoding: solana.EncodingBase64, Commitment: rpc.CommitmentFinalized})
		require(t, err)
		if len(a.Value) != 3 {
			t.Fatal("missing pool or position")
		}
		for i, v := range a.Value {
			if v == nil || v.Owner.String() != common.DammV2ProgramID || len(v.Data.GetBinary()) != []int{1112, 408, 408}[i] {
				t.Fatal("unexpected layout")
			}
		}
		u := binary.LittleEndian.Uint64
		b := a.Value[0].Data.GetBinary()
		if u(b[568:]) != 0 || u(b[576:]) != 0 || u(b[592:]) != 0 {
			t.Fatal("unsupported fee counters")
		}
		lp, protocol := u(b[584:]), u(b[608:])
		builder, artist := u(a.Value[1].Data.GetBinary()[208:]), u(a.Value[2].Data.GetBinary()[208:])
		t.Log("final slot", a.Context.Slot, "LP", lp, "protocol", protocol, "builder", builder, "artist", artist, "DBC outstanding", state.Pool.CreatorQuoteFee, state.Pool.PartnerQuoteFee)
		metrics := state.Pool.Metrics
		if metrics.TotalTradingQuoteFee != 808082 || metrics.TotalProtocolQuoteFee != 202020 || state.Pool.CreatorQuoteFee != 0 || state.Pool.PartnerQuoteFee != 0 || lp != 51579 || protocol != 12893 || builder != lp*80/100 || artist != lp*20/100 {
			t.Fatal("claims do not match first-round shares")
		}
		for role, wallet := range map[string]solana.PublicKey{"builder": m.Builder, "artist": m.Artist} {
			var msg struct{ Error string }
			exercise(t, h, "/v1/fees/claim", launch.Claim{Wallet: wallet, Mint: m.Mint, Source: "damm", Role: role, Migration: req.Migration}, 422, &msg)
			if msg.Error != "no fees or output available" {
				t.Fatal(msg.Error)
			}
			exercise(t, h, "/v1/fees/claim", launch.Claim{Wallet: wallet, Mint: m.Mint, Source: "dbc", Role: role}, 422, &msg)
			if msg.Error != "no fees available" {
				t.Fatal(msg.Error)
			}
		}
		// Reconcile the four finalized wallet deltas with the two pools' cumulative metrics.
		var gross, costs uint64
		for i, raw := range []string{"64zYuf2EJNoWz7GPxYSy1ZWi7LogLHRm6irA62HvSgyxkkq7h2dsU6QFx2YvmSr2X5FXYfUgnT2UdRLPaKP73QiD", "5TqwTzwv1y58V58pVCNeEGK66KXsE4QBrsKcf3gSX7b547yPpLnHZpn75pkrourBaWEmyLm2LimeYn9VV7T8e8vR", "3Reirgg3GwzPr43a3j6o8WVgRKN1zfpxfUyFFVGLiWi9EFeS8xHC4BitUcwdunyMvvjQmEjNkxaGuEbysCwxyEGd", "3ATUzqKpFDMGkAzLqG4Ti3u6XktwooiGxmVWeAPnN6SvpXVSJ1PCdtaQBnELwLzgwq4oZk1Ba3QvM22hfP6d7kEw"} {
			sig, err := solana.SignatureFromBase58(raw)
			require(t, err)
			result, err := s.RPC.GetTransaction(ctx, sig, &rpc.GetTransactionOpts{Commitment: rpc.CommitmentFinalized, Encoding: solana.EncodingBase64})
			require(t, err)
			tx, err := result.Transaction.GetTransaction()
			require(t, err)
			meta := result.Meta
			wallet, market := m.Builder, pool
			if i%2 == 1 {
				wallet = m.Artist
			}
			if i >= 2 {
				market = proof.Pool
			}
			if meta == nil || meta.Err != nil || tx.Signatures[0] != sig || tx.Message.AccountKeys[0] != wallet {
				t.Fatal("wrong claim receipt")
			}
			_, err = tx.Message.GetAccountIndex(market)
			require(t, err)
			ata, _, err := solana.FindAssociatedTokenAddress(wallet, m.Mint)
			require(t, err)
			index, err := tx.Message.GetAccountIndex(ata)
			require(t, err)
			rent := meta.PostBalances[index] - meta.PreBalances[index]
			paid := meta.PostBalances[0] + meta.Fee + rent - meta.PreBalances[0]
			if paid != []uint64{646465, 161617, builder, artist}[i] || meta.Fee != 5000 || rent != []uint64{0, 0, 754475, 754475}[i] {
				t.Fatal("unexpected receipt", sig)
			}
			gross += paid
			costs += meta.Fee + rent
			t.Log("claim", result.Slot, wallet, "gross", paid, "fee", meta.Fee, "rent", rent)
		}
		total := metrics.TotalTradingQuoteFee + metrics.TotalProtocolQuoteFee + lp + protocol
		if total != 1074574 || gross+metrics.TotalProtocolQuoteFee+protocol+1 != total {
			t.Fatal("fee reconciliation failed")
		}
		t.Log("combined", total, "protocol", protocol+metrics.TotalProtocolQuoteFee, "paid", gross, "rounding", 1, "net wallet delta", int64(gross)-int64(costs))
		return
	}
	if _, err := os.Stat(file(step)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("prior submission or inaccessible receipt, reconcile first")
	}
	keys := filepath.Join(os.Getenv("CANON_TRIAL_KEYS"), "canon-devnet-01a28952")
	load := func(path string) solana.PrivateKey {
		k, e := solana.PrivateKeyFromSolanaKeygenFile(path)
		require(t, e)
		return k
	}
	builder := load(os.Getenv("SOLANA_KEYPAIR_PATH"))
	buyer := load(filepath.Join(keys, "buyer.json"))
	artist := load(filepath.Join(keys, "artist.json"))
	if builder.PublicKey() != m.Builder || artist.PublicKey() != m.Artist || buyer.PublicKey().String() != "2KiGq47z3erbVyojKm8xFTDAtmA2EDNXFCUFbyskdSvq" {
		t.Fatal("wrong wallets")
	}
	submit := func(tx *solana.Transaction, cap uint64, signers ...solana.PrivateKey) *rpc.TransactionMeta {
		t.Helper()
		_, err := tx.Sign(func(pub solana.PublicKey) *solana.PrivateKey {
			for i := range signers {
				if signers[i].PublicKey() == pub {
					return &signers[i]
				}
			}
			return nil
		})
		require(t, err)
		sim, err := s.RPC.SimulateTransactionWithOpts(ctx, tx, &rpc.SimulateTransactionOpts{SigVerify: true, Commitment: rpc.CommitmentConfirmed})
		require(t, err)
		v := sim.Value
		if v.Err != nil || len(v.PreBalances) == 0 || len(v.PostBalances) == 0 || v.PreBalances[0] > v.PostBalances[0]+cap {
			t.Fatal("simulation failed or exceeded cap", v.Err)
		}
		sig := tx.Signatures[0]
		f, err := os.OpenFile(file(step), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		require(t, err)
		_, err = f.WriteString(sig.String())
		require(t, err)
		require(t, f.Sync())
		require(t, f.Close())
		t.Log(step, "signature", sig)
		sent, err := s.RPC.SendTransactionWithOpts(ctx, tx, rpc.TransactionOpts{PreflightCommitment: rpc.CommitmentConfirmed})
		require(t, err)
		if sent != sig {
			t.Fatal("unexpected signature")
		}
		for {
			if ctx.Err() != nil {
				t.Fatal("recheck signature before taking action", sig)
			}
			receipt, err := s.RPC.GetTransaction(ctx, sig, &rpc.GetTransactionOpts{Commitment: rpc.CommitmentFinalized, Encoding: solana.EncodingBase64})
			if err != nil {
				time.Sleep(2 * time.Second)
				continue
			}
			if receipt.Meta == nil || receipt.Meta.Err != nil {
				t.Fatal("failed transaction", sig)
			}
			meta := receipt.Meta
			t.Log("finalized slot", receipt.Slot, "fee", meta.Fee, "payer change", int64(meta.PostBalances[0])-int64(meta.PreBalances[0]))
			return meta
		}
	}
	build := func(ix []solana.Instruction) *solana.Transaction {
		block, err := s.RPC.GetLatestBlockhash(ctx, rpc.CommitmentConfirmed)
		require(t, err)
		tx, err := solana.NewTransaction(ix, block.Value.Blockhash, solana.TransactionPayer(m.Builder))
		require(t, err)
		return tx
	}
	const budget = 101_100_000
	const threshold = 100_000_000
	var prepared launch.Prepared
	signer := buyer
	switch step {
	case "fund":
		if state.Pool.IsMigrated != 0 || state.Pool.QuoteReserve != 0 {
			t.Fatal("wrong starting state")
		}
		bal, err := s.RPC.GetBalance(ctx, buyer.PublicKey(), rpc.CommitmentConfirmed)
		require(t, err)
		rent, err := s.RPC.GetMinimumBalanceForRentExemption(ctx, 165, rpc.CommitmentConfirmed)
		require(t, err)
		target := budget + 2*rent + 5000
		if target > 104_000_000 || bal.Value >= target {
			t.Fatal("unexpected funding requirement")
		}
		t.Log("top up", target-bal.Value)
		submit(build([]solana.Instruction{system.NewTransferInstruction(target-bal.Value, m.Builder, buyer.PublicKey()).Build()}), 104_005_000, builder)
		return
	case "migrate":
		if state.Pool.IsMigrated != 0 || state.Pool.QuoteReserve != threshold {
			t.Fatal("curve not ready")
		}
		var failure struct{ Error string }
		exercise(t, h, "/v1/quote", launch.Order{Mint: m.Mint, Wallet: buyer.PublicKey(), Side: "buy", Amount: "1000000"}, 422, &failure)
		if failure.Error != "awaiting migration" {
			t.Fatal(failure.Error)
		}
		first, second := solana.NewWallet(), solana.NewWallet()
		ix, err := s.DBC.MigrateToDammV2(ctx, sdk.MigrateToDammV2Params{Pool: pool, Payer: m.Builder, FirstPositionMint: first.PublicKey(), SecondPositionMint: second.PublicKey()})
		require(t, err)
		tx := build(ix)
		submit(tx, 75_000_000, builder, first.PrivateKey, second.PrivateKey)
		req.Migration = tx.Signatures[0].String()
		exercise(t, h, "/v1/launch/locks", req, 200, &proof)
		t.Logf("migration proof %+v", proof)
		return
	case "complete", "sell", "buy":
		order := launch.Order{Mint: m.Mint, Wallet: buyer.PublicKey(), Side: "buy", Mode: "partialFill", Amount: "101100000"}
		if step == "complete" {
			if state.Pool.IsMigrated != 0 || state.Pool.QuoteReserve != 0 {
				t.Fatal("unexpected reserve")
			}
		} else {
			if proof.Total == "" {
				t.Fatal("missing proof")
			}
			order.Migration = req.Migration
			order.Side = step
			order.Mode = "exactIn"
			order.Amount = "10000000"
			if step == "sell" {
				order.Amount = "4000000000"
			}
		}
		var quote struct {
			QuoteID string
			Quote   launch.Preview
		}
		exercise(t, h, "/v1/quote", order, 200, &quote)
		exercise(t, h, "/v1/"+order.Side, map[string]any{"wallet": buyer.PublicKey(), "quoteId": quote.QuoteID}, 200, &prepared)
		if prepared.Quote != quote.Quote || quote.Quote.Side != order.Side {
			t.Fatal("quote mismatch")
		}
		q := quote.Quote
		if step == "complete" && (q.In > budget || q.In-q.LP-q.Protocol != threshold || q.Pool != pool) {
			t.Fatal("unexpected completion fill")
		}
		if step == "sell" && q.In != 4_000_000_000 || step == "buy" && q.In != 10_000_000 {
			t.Fatal("wrong DAMM input")
		}
	case "builder", "artist", "dbc-builder", "dbc-artist":
		if proof.Total == "" {
			t.Fatal("missing proof")
		}
		signer = builder
		source, role, migration := "damm", step, req.Migration
		if step == "dbc-builder" || step == "dbc-artist" {
			source, role, migration = "dbc", step[4:], ""
		}
		if role == "artist" {
			signer = artist
		}
		exercise(t, h, "/v1/fees/claim", launch.Claim{Wallet: signer.PublicKey(), Mint: m.Mint, Source: source, Role: role, Migration: migration}, 200, &prepared)
		if source == "dbc" {
			expected := state.Pool.CreatorQuoteFee
			if role == "artist" {
				expected = state.Pool.PartnerQuoteFee
			}
			q := prepared.Quote
			if q.Venue != "dbc" || q.Pool != pool || q.Out != expected || q.Rent != 0 || q.Fee != 5000 || q.Out <= q.Fee {
				t.Fatal("unexpected DBC claim", q)
			}
		}
		if prepared.Quote.Side != "claim" {
			t.Fatal("expected claim")
		}
	default:
		t.Fatal("unexpected step")
	}
	verifyPrepared(t, prepared, signer.PublicKey().String())
	q := prepared.Quote
	if q.Mint != m.Mint || q.Wallet != signer.PublicKey() || q.Out == 0 || step != "complete" && step != "dbc-artist" && step != "dbc-builder" && (q.Venue != "damm" || q.Pool != proof.Pool) {
		t.Fatal("wrong market")
	}
	tx, err := solana.TransactionFromBase64(prepared.Transaction)
	require(t, err)
	t.Logf("quote %+v", q)
	cap := q.Fee + q.Rent
	if q.Side == "buy" {
		cap += q.In
	}
	meta := submit(tx, cap, signer)
	reconcile(t, q, tx, meta)
	if step == "complete" {
		p, err := s.DBC.GetPool(ctx, pool)
		require(t, err)
		if p.QuoteReserve != threshold || p.CreatorQuoteFee+p.PartnerQuoteFee != q.LP || p.ProtocolQuoteFee != q.Protocol {
			t.Fatal("curve accounting mismatch")
		}
		t.Log("reserve", p.QuoteReserve, "builder", p.CreatorQuoteFee, "artist", p.PartnerQuoteFee)
	}
}
