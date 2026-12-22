package launch

import (
	"bytes"
	"context"
	"errors"
	"math"
	"math/big"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/MeteoraAg/dbc-go/helpers"
	sdk "github.com/MeteoraAg/dbc-go/instructions"
	"github.com/gagliardetto/solana-go"
	ata "github.com/gagliardetto/solana-go/programs/associated-token-account"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/programs/token"
	"github.com/gagliardetto/solana-go/rpc"
)

// TestAnyParentLocal takes unlisted parents through a whole market on a private
// validator. scripts/test-any-parent.sh starts one with Devnet's programs.
func TestAnyParentLocal(t *testing.T) {
	url := os.Getenv("CANON_LOCAL_RPC")
	if url == "" {
		t.Skip("run scripts/test-any-parent.sh")
	}
	if !strings.HasPrefix(url, "http://127.0.0.1:") {
		t.Fatal("this test creates keys and must stay on loopback")
	}
	client, err := sdk.NewDbcClient(url)
	check(t, err)
	s := &Service{RPC: rpc.NewWithCommitment(url, rpc.CommitmentConfirmed), DBC: client}
	t.Cleanup(s.Close)
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)
	t.Cleanup(cancel)
	owner, canon := solana.NewWallet().PrivateKey, solana.NewWallet().PrivateKey
	real, seeded := treasury, catalogJSON
	treasury = canon.PublicKey()
	catalogJSON = bytes.ReplaceAll(seeded, []byte(real.String()), []byte(treasury.String()))
	t.Cleanup(func() { treasury, catalogJSON = real, seeded })
	// DBC's authority fronts migration rent. It is funded on Devnet, not here.
	for _, k := range []solana.PublicKey{owner.PublicKey(), canon.PublicKey(), helpers.DerivePoolAuthorityPDA()} {
		_, err := s.RPC.RequestAirdrop(ctx, k, 100*solana.LAMPORTS_PER_SOL, rpc.CommitmentConfirmed)
		check(t, err)
	}
	wait := func(sig solana.Signature, finalized bool) {
		t.Helper()
		for range 300 {
			r, err := s.RPC.GetSignatureStatuses(ctx, true, sig)
			if err == nil && r.Value[0] != nil {
				if r.Value[0].Err != nil {
					t.Fatal(sig, r.Value[0].Err)
				}
				if st := r.Value[0].ConfirmationStatus; st == rpc.ConfirmationStatusFinalized || (!finalized && st == rpc.ConfirmationStatusConfirmed) {
					return
				}
			}
			time.Sleep(100 * time.Millisecond)
		}
		t.Fatal("not confirmed", sig)
	}
	sign := func(tx *solana.Transaction, keys ...solana.PrivateKey) solana.Signature {
		t.Helper()
		_, err := tx.Sign(func(k solana.PublicKey) *solana.PrivateKey {
			for i := range keys {
				if keys[i].PublicKey() == k {
					return &keys[i]
				}
			}
			return nil
		})
		check(t, err)
		sig, err := s.RPC.SendTransactionWithOpts(ctx, tx, rpc.TransactionOpts{PreflightCommitment: rpc.CommitmentConfirmed})
		check(t, err)
		wait(sig, false)
		return sig
	}
	send := func(ix []solana.Instruction, keys ...solana.PrivateKey) solana.Signature {
		t.Helper()
		h, err := s.RPC.GetLatestBlockhash(ctx, rpc.CommitmentConfirmed)
		check(t, err)
		tx, err := solana.NewTransaction(ix, h.Value.Blockhash, solana.TransactionPayer(keys[0].PublicKey()))
		check(t, err)
		return sign(tx, keys...)
	}
	for range 100 {
		if b, err := s.RPC.GetBalance(ctx, canon.PublicKey(), rpc.CommitmentConfirmed); err == nil && b.Value > 0 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	mintToken := func(decimals uint8, whole uint64, freeze bool) solana.PublicKey {
		t.Helper()
		key := solana.NewWallet().PrivateKey
		mint, me := key.PublicKey(), owner.PublicKey()
		rent, err := s.RPC.GetMinimumBalanceForRentExemption(ctx, 82, rpc.CommitmentConfirmed)
		check(t, err)
		freezer := solana.PublicKey{}
		if freeze {
			freezer = me
		}
		init := token.NewInitializeMint2InstructionBuilder().SetDecimals(decimals).SetMintAuthority(me).SetMintAccount(mint)
		if freeze {
			init.SetFreezeAuthority(freezer)
		}
		account, _, err := solana.FindAssociatedTokenAddress(me, mint)
		check(t, err)
		send([]solana.Instruction{
			system.NewCreateAccountInstruction(rent, 82, solana.TokenProgramID, me, mint).Build(),
			init.Build(), ata.NewCreateInstruction(me, me, mint).Build(),
			token.NewMintToInstruction(whole*pow10(decimals), mint, account, me, nil).Build(),
		}, owner, key)
		return mint
	}
	held := func(wallet, mint solana.PublicKey) uint64 {
		t.Helper()
		a, _, err := solana.FindAssociatedTokenAddress(wallet, mint)
		check(t, err)
		b, err := s.RPC.GetTokenAccountBalance(ctx, a, rpc.CommitmentConfirmed)
		if err != nil {
			return 0
		}
		n, err := strconv.ParseUint(b.Value.Amount, 10, 64)
		check(t, err)
		return n
	}
	for name, mint := range map[string]solana.PublicKey{"freezable": mintToken(6, 1000, true), "4 decimals": mintToken(4, 1000, false), "no supply": owner.PublicKey(), "SOL": solana.WrappedSol} {
		var invalid Invalid
		if _, err := s.LearnParent(ctx, mint); !errors.As(err, &invalid) {
			t.Fatal(name, "accepted", err)
		}
	}
	for _, tc := range []struct {
		decimals uint8
		target   uint64 // whole tokens
	}{{9, 1_000_000}, {9, 1_000}, {5, 100_000}, {6, 10_000}} {
		t.Run(strconv.Itoa(int(tc.decimals))+" decimals, "+strconv.FormatUint(tc.target, 10), func(t *testing.T) {
			one := pow10(tc.decimals)
			quote := mintToken(tc.decimals, 5*tc.target, false)
			p, err := s.LearnParent(ctx, quote)
			check(t, err)
			target := tc.target * one
			if _, found, err := s.SharedConfig(ctx, p, target); err != nil || found {
				t.Fatal("unexpected config", found, err)
			}
			config, mint := solana.NewWallet().PrivateKey, solana.NewWallet().PrivateKey
			m := Market{Builder: owner.PublicKey(), Treasury: canon.PublicKey(), Config: config.PublicKey(), Mint: mint.PublicKey(), QuoteMint: quote}
			if _, err = s.ConfigWithTarget(ctx, m, target+1); err == nil {
				t.Fatal("accepted an odd target")
			}
			ix, err := s.ConfigWithTarget(ctx, m, target)
			check(t, err)
			send(ix, owner, config)
			if got, found, err := s.SharedConfig(ctx, p, target); err != nil || !found || got != m.Config {
				t.Fatal("config not reusable", got, found, err)
			}
			spend := uint64(0)
			if tc.decimals != 9 {
				spend = target / 50
			}
			for _, n := range []uint64{1, target/99*100 + 100, 2 * target, math.MaxUint64} {
				if _, _, err = s.LaunchInstructions(ctx, m, "Any parent", "ANY", "https://example.org/any.json", n); err == nil {
					t.Fatal("accepted a first buy of", n)
				}
			}
			ix, first, err := s.LaunchInstructions(ctx, m, "Any parent", "ANY", "https://example.org/any.json", spend)
			check(t, err)
			paid := held(owner.PublicKey(), quote)
			send(ix, owner, mint)
			if got := paid - held(owner.PublicKey(), quote); got != spend || (first != nil) != (spend > 0) {
				t.Fatal("first buy paid", got, "expected", spend)
			}
			if first != nil && (first.In != spend || held(owner.PublicKey(), m.Mint) != first.Out) {
				t.Fatal("first buy received", held(owner.PublicKey(), m.Mint), "quoted", first.Out)
			}
			found, err := s.Find(ctx, m.Mint)
			check(t, err)
			if found != m || s.Listed(m.Mint) {
				t.Fatal("wrong market", found)
			}
			trade := func(side, mode string, n uint64, migration string) Preview {
				t.Helper()
				o := Order{Mint: m.Mint, Wallet: owner.PublicKey(), Side: side, Mode: mode, Amount: strconv.FormatUint(n, 10), Migration: migration}
				q, err := s.Prepare(ctx, o)
				check(t, err)
				tx, err := solana.TransactionFromBase64(q.Transaction)
				check(t, err)
				base, money := held(owner.PublicKey(), m.Mint), held(owner.PublicKey(), quote)
				sign(tx, owner)
				dBase, dMoney := int64(held(owner.PublicKey(), m.Mint)-base), int64(held(owner.PublicKey(), quote)-money)
				wantBase, wantMoney := int64(q.Quote.Out), -int64(q.Quote.In)
				if side == "sell" {
					wantBase, wantMoney = -int64(q.Quote.In), int64(q.Quote.Out)
				}
				if dBase != wantBase || dMoney != wantMoney {
					t.Fatal(side, "moved", dBase, dMoney, "quoted", wantBase, wantMoney)
				}
				return q.Quote
			}
			close := func(label string, got string, q Preview) {
				t.Helper()
				price, _ := new(big.Float).SetString(got)
				shown, _ := price.Float64()
				base, money := float64(q.Out)/1e6, float64(q.In)/float64(one)
				if q.Side == "sell" {
					base, money = float64(q.In)/1e6, float64(q.Out)/float64(one)
				}
				if paid := money / base; math.Abs(shown/paid-1) > 0.05 {
					t.Fatal(label, "price", shown, "but paid", paid)
				}
			}
			small := trade("buy", "exactIn", target/1000, "")
			v, err := s.Inspect(ctx, m)
			check(t, err)
			stats, err := s.Metrics(m, v)
			check(t, err)
			close("curve", stats.Price, small)
			trade("sell", "exactIn", small.Out/2, "")
			trade("buy", "exactOut", 5_000_000, "")
			// Holders can always burn. That must not hide the market.
			account, _, err := solana.FindAssociatedTokenAddress(owner.PublicKey(), m.Mint)
			check(t, err)
			send([]solana.Instruction{token.NewBurnInstruction(1, account, m.Mint, owner.PublicKey(), nil).Build()}, owner)
			_, err = s.Inspect(ctx, m)
			check(t, err)
			trade("buy", "partialFill", 2*target, "")
			pool, err := m.Pool()
			check(t, err)
			a, b := solana.NewWallet().PrivateKey, solana.NewWallet().PrivateKey
			ix, err = s.DBC.MigrateToDammV2(ctx, sdk.MigrateToDammV2Params{Pool: pool, Payer: owner.PublicKey(), FirstPositionMint: a.PublicKey(), SecondPositionMint: b.PublicKey()})
			check(t, err)
			wait(send(ix, owner, a, b), true)
			sig, err := s.Migration(ctx, m)
			check(t, err)
			proof, err := s.VerifyLocks(ctx, m, sig)
			check(t, err)
			after := trade("buy", "exactIn", target/100, "")
			v, err = s.Inspect(ctx, m)
			check(t, err)
			stats, err = s.Metrics(m, v)
			check(t, err)
			close("migrated", stats.Price, after)
			trade("sell", "exactIn", after.Out/2, "")
			claimed := map[string]Preview{}
			for _, source := range []string{"dbc", "damm"} {
				q, err := s.PrepareClaim(ctx, Claim{Mint: m.Mint, Wallet: canon.PublicKey(), Role: "treasury", Source: source})
				check(t, err)
				if q.Quote.Burn != q.Quote.Out/2 || q.Quote.Burn == 0 {
					t.Fatal("wrong burn", q.Quote.Burn, q.Quote.Out)
				}
				before, err := s.RPC.GetTokenSupply(ctx, quote, rpc.CommitmentConfirmed)
				check(t, err)
				money := held(canon.PublicKey(), quote)
				tx, err := solana.TransactionFromBase64(q.Transaction)
				check(t, err)
				sign(tx, canon)
				now, err := s.RPC.GetTokenSupply(ctx, quote, rpc.CommitmentConfirmed)
				check(t, err)
				x, _ := strconv.ParseUint(before.Value.Amount, 10, 64)
				y, _ := strconv.ParseUint(now.Value.Amount, 10, 64)
				if x-y != q.Quote.Burn || held(canon.PublicKey(), quote)-money != q.Quote.Out-q.Quote.Burn {
					t.Fatal(source, "burned", x-y, "expected", q.Quote.Burn)
				}
				claimed[source] = q.Quote
				t.Log(source, "claimed", q.Quote.Out, "burned", x-y, "raw units")
			}
			for range 20 {
				check(t, s.readBurns(ctx, quote, []Market{m}))
				if len(s.Burns(m.Mint)) == 2 {
					break
				}
				time.Sleep(time.Second)
			}
			burns := s.Burns(m.Mint)
			if len(burns) != 2 || burns[0].Source != "damm" || burns[1].Source != "dbc" {
				t.Fatal("burn history", burns)
			}
			for i, q := range []Preview{claimed["damm"], claimed["dbc"]} {
				if burns[i].Gross != q.Out || burns[i].Burned != q.Burn {
					t.Fatal("burn history amounts", burns[i], q.Out, q.Burn)
				}
			}
			var h History
			for range 20 { // History waits for finality.
				if h, err = s.Recent(ctx, m); err == nil && len(h.Fills) >= 6 {
					break
				}
				time.Sleep(time.Second)
			}
			check(t, err)
			if first != nil {
				launch := h.Fills[len(h.Fills)-1]
				if launch.Side != "buy" || launch.Base != units(first.Out, 1e6).FloatString(6) || launch.Quote != units(first.In, int64(one)).FloatString(int(tc.decimals)) {
					t.Fatal("first buy missing from history", launch, *first)
				}
				t.Log("first buy", first.In, "received", first.Out)
			}
			if len(h.Fills) < 6 {
				t.Fatal("missing history", len(h.Fills))
			}
			for _, f := range h.Fills {
				if f.Venue == "dbc" && f.Side == "buy" && f.Base == units(small.Out, 1e6).FloatString(6) {
					if f.Quote != units(small.In, int64(one)).FloatString(int(tc.decimals)) {
						t.Fatal("history amount", f.Quote)
					}
				}
			}
			t.Log("unlocked", proof.Builder.Unlocked, "fills", len(h.Fills), "price", stats.Price)
		})
	}
}
