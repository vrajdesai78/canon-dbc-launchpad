package launch

import (
	"context"
	"encoding/json"
	sdk "github.com/MeteoraAg/dbc-go/instructions"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/rpc"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// TestReef is a one-market, opt-in Devnet acceptance run. Never resend a recorded signature.
func TestReef(t *testing.T) {
	if os.Getenv("CANON_REEF") != "1" {
		t.Skip("explicit Devnet run only")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 14*time.Minute)
	defer cancel()
	s, e := Open(ctx, "https://api.devnet.solana.com")
	check(t, e)
	defer s.Close()
	r := s.RPC
	home, e := os.UserHomeDir()
	check(t, e)
	root := filepath.Join(home, ".config/solana")
	dir := filepath.Join(root, "canon-reef-01")
	m := Market{
		Builder:   solana.MustPublicKeyFromBase58("BiYtEZCSyZLHPj1eK2zrx5xd8AHfQoxwkQxz15ZRtMZQ"),
		Artist:    treasury,
		Config:    solana.MustPublicKeyFromBase58("9JEv4Vdg2r56nQacnSYpj8fx9PTXFF8SmfiB551T8NxT"),
		Mint:      solana.MustPublicKeyFromBase58("E8p2wdtoyErv6io1G1GqH6nQ2rJ3ShJgReEcJqFbLjhm"),
		QuoteMint: tide,
	}
	builder, e := solana.PrivateKeyFromSolanaKeygenFile(filepath.Join(root, "id.json"))
	check(t, e)
	buyer := signer(t, filepath.Join(root, "canon-devnet-01a28952"), "buyer")
	partner := signer(t, dir, "partner")
	cfg := signer(t, dir, "config")
	mint := signer(t, dir, "mint")
	if builder.PublicKey() != m.Builder || partner.PublicKey() != m.Artist || cfg.PublicKey() != m.Config || mint.PublicKey() != m.Mint || buyer.PublicKey().String() != "2KiGq47z3erbVyojKm8xFTDAtmA2EDNXFCUFbyskdSvq" {
		t.Fatal("fixture mismatch")
	}
	pool, e := m.Pool()
	check(t, e)
	t.Log("pool", pool)
	file := func(id string) string { return filepath.Join(dir, id+".sig") }

	signature := func(id string) string { b, e := os.ReadFile(file(id)); check(t, e); return string(b) }
	done := func(id string) bool {
		_, err := os.Stat(file(id))
		if os.IsNotExist(err) {
			return false
		}
		check(t, err)
		v, err := r.GetTransaction(ctx, solana.MustSignatureFromBase58(signature(id)), &rpc.GetTransactionOpts{Encoding: solana.EncodingBase64, Commitment: rpc.CommitmentFinalized})
		check(t, err)
		if v.Meta == nil || v.Meta.Err != nil {
			t.Fatal("unconfirmed checkpoint", id)
		}
		time.Sleep(1500 * time.Millisecond)
		return true
	}
	submit := func(id string, tx *solana.Transaction, keys ...solana.PrivateKey) *rpc.TransactionMeta {
		_, e := tx.Sign(func(k solana.PublicKey) *solana.PrivateKey {
			for i := range keys {
				if keys[i].PublicKey() == k {
					return &keys[i]
				}
			}
			return nil
		})
		check(t, e)
		sig := tx.Signatures[0]
		t.Log(id, sig)
		time.Sleep(3500 * time.Millisecond)
		f, e := os.OpenFile(file(id), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		check(t, e)
		_, e = f.WriteString(sig.String())
		check(t, e)
		check(t, f.Close())
		_, e = r.SendTransactionWithOpts(ctx, tx, rpc.TransactionOpts{PreflightCommitment: rpc.CommitmentConfirmed})
		check(t, e)
		for {
			time.Sleep(1500 * time.Millisecond)
			v, e := r.GetTransaction(ctx, sig, &rpc.GetTransactionOpts{Encoding: solana.EncodingBase64, Commitment: rpc.CommitmentConfirmed})
			if e == rpc.ErrNotFound {
				continue
			}
			check(t, e)
			if v.Meta == nil || v.Meta.Err != nil {
				t.Fatal(id, "failed")
			}
			return v.Meta
		}
	}
	build := func(ix []solana.Instruction) *solana.Transaction {
		h, e := r.GetLatestBlockhash(ctx, rpc.CommitmentConfirmed)
		check(t, e)
		tx, e := solana.NewTransaction(ix, h.Value.Blockhash, solana.TransactionPayer(m.Builder))
		check(t, e)
		return tx
	}
	if !done("config") {
		ix, e := s.ConfigInstructions(ctx, m)
		check(t, e)
		submit("config", build(ix), builder, cfg)
	}
	if !done("pool") {
		ix, e := s.PoolInstructions(ctx, m, "Reef", "REEF", "http://localhost:3000/reef.json")
		check(t, e)
		submit("pool", build(ix), builder, mint)
	}
	if !done("fund") {
		submit("fund", build([]solana.Instruction{system.NewTransferInstruction(10000000, m.Builder, m.Artist).Build()}), builder)
	}
	supplyNow := func() uint64 {
		v, e := r.GetTokenSupply(ctx, tide, rpc.CommitmentConfirmed)
		check(t, e)
		n, e := strconv.ParseUint(v.Value.Amount, 10, 64)
		check(t, e)
		return n
	}
	execute := func(id string, p Prepared, key solana.PrivateKey) {
		q := p.Quote
		t.Logf("%s in=%d out=%d lp=%d protocol=%d burn=%d", id, q.In, q.Out, q.LP, q.Protocol, q.Burn)
		data, e := json.Marshal(q)
		check(t, e)
		check(t, os.WriteFile(filepath.Join(dir, id+".preview"), data, 0600))
		tx, e := solana.TransactionFromBase64(p.Transaction)
		check(t, e)
		var before uint64
		if q.Burn > 0 {
			before = supplyNow()
		}
		meta := submit(id, tx, key)
		value := func(rows []rpc.TokenBalance, mint solana.PublicKey) int64 {
			for _, v := range rows {
				if v.Owner != nil && *v.Owner == q.Wallet && v.Mint == mint {
					n, e := strconv.ParseInt(v.UiTokenAmount.Amount, 10, 64)
					check(t, e)
					return n
				}
			}
			return 0
		}
		delta := func(k solana.PublicKey) int64 {
			return value(meta.PostTokenBalances, k) - value(meta.PreTokenBalances, k)
		}
		base, quote := int64(q.Out), -int64(q.In)
		if q.Side != "buy" {
			base, quote = -int64(q.In), int64(q.Out-q.Burn)
		}
		if delta(m.Mint) != base || delta(tide) != quote || meta.Fee != q.Fee {
			t.Fatal("execution mismatch", delta(m.Mint), delta(tide))
		}
		if q.Burn > 0 {
			after := supplyNow()
			t.Log("supply", before, after)
			if before-after != q.Burn || q.Burn != q.Out/2 {
				t.Fatal("burn mismatch")
			}
		}
	}
	mig := ""
	trade := func(id, side, amount, mode string) {
		if done(id) {
			return
		}
		p, e := s.Prepare(ctx, Order{Mint: m.Mint, Wallet: buyer.PublicKey(), Migration: mig, Side: side, Amount: amount, Mode: mode})
		check(t, e)
		execute(id, p, buyer)
	}
	claims := func(source string) {
		for _, role := range []string{"builder", "treasury"} {
			id := source + "-" + role
			if done(id) {
				continue
			}
			key := builder
			if role == "treasury" {
				key = partner
			}
			p, e := s.PrepareClaim(ctx, Claim{Mint: m.Mint, Wallet: key.PublicKey(), Role: role, Source: source, Migration: mig})
			check(t, e)
			execute(id, p, key)
		}
	}
	trade("buy", "buy", "200000000", "exactIn")
	trade("sell", "sell", "1000000000", "exactIn")
	trade("fill", "buy", "1000000000", "partialFill")
	claims("dbc")
	if !done("migration") {
		a, b := signer(t, dir, "first"), signer(t, dir, "second")
		ix, e := s.DBC.MigrateToDammV2(ctx, sdk.MigrateToDammV2Params{Pool: pool, Payer: m.Builder, FirstPositionMint: a.PublicKey(), SecondPositionMint: b.PublicKey()})
		check(t, e)
		submit("migration", build(ix), builder, a, b)
		time.Sleep(16 * time.Second)
	}
	mig = signature("migration")
	if !done("lock") {
		// REEF migration left exactly one raw unit in the creator position.
		program := solana.MustPublicKeyFromBase58("cpamdpZCGKUy5JxQXB4dcpGPiikHawvSWAd6mEn1sGG")
		nftMint := signer(t, dir, "first").PublicKey()
		pda := func(seeds ...[]byte) solana.PublicKey {
			k, _, e := solana.FindProgramAddress(seeds, program)
			check(t, e)
			return k
		}
		dest := solana.MustPublicKeyFromBase58("615uzGsMwBJG5EVnRnM5pVkeXtQJfDrsKVKig6VKoAZR")
		pos := pda([]byte("position"), nftMint[:])
		if pos.String() != "825WQkWEidNQjYQ5WXzLqTy8izBPWwQ8g9MUUpfx6BQN" {
			t.Fatal("wrong position")
		}
		a, e := r.GetAccountInfo(ctx, pos)
		check(t, e)
		if liquidity(a.Value.Data.GetBinary()[152:168]).String() != "1" {
			t.Fatal("unexpected remainder")
		}
		meta := solana.Meta
		ix := solana.NewInstruction(program, solana.AccountMetaSlice{meta(dest).WRITE(), meta(pos).WRITE(), meta(pda([]byte("position_nft_account"), nftMint[:])), meta(m.Builder).SIGNER(), meta(pda([]byte("__event_authority"))), meta(program)}, append([]byte{165, 176, 125, 6, 231, 171, 186, 213, 1}, make([]byte, 15)...))
		submit("lock", build([]solana.Instruction{ix}), builder)
		time.Sleep(17 * time.Second)
	}
	proof, e := s.VerifyLocks(ctx, m, solana.MustSignatureFromBase58(mig))
	check(t, e)
	t.Log("locked", proof.Pool, proof.Builder.Permanent, proof.Artist.Permanent)
	trade("post-buy", "buy", "50000000", "exactIn")
	trade("post-sell", "sell", "100000000", "exactIn")
	claims("damm")
}
