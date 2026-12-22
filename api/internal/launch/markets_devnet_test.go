package launch

import (
	"context"
	"encoding/json"
	sdk "github.com/MeteoraAg/dbc-go/instructions"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestParentMarkets creates only the three named Devnet pairs. Check accounts before resuming.
func TestParentMarkets(t *testing.T) {
	if os.Getenv("CANON_PARENT_MARKETS") != "1" {
		t.Skip("explicit Devnet seed only")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)
	defer cancel()
	s, e := Open(ctx, "https://api.devnet.solana.com")
	check(t, e)
	defer s.Close()
	home, e := os.UserHomeDir()
	check(t, e)
	root := filepath.Join(home, ".config/solana")
	dir := filepath.Join(root, "canon-parents-01")
	check(t, os.MkdirAll(dir, 0700))
	builder, e := solana.PrivateKeyFromSolanaKeygenFile(filepath.Join(root, "id.json"))
	check(t, e)
	quotes := []solana.PublicKey{
		solana.MustPublicKeyFromBase58("4R5fUdm2hiVJWEtdDBaeUDoC28bbqRHQFcrbkGBEkDNE"),
		solana.MustPublicKeyFromBase58("5qRrmr76HHngg825tMyz5XJbGntKoZDQT2LCTeHRfDbD"),
		solana.MustPublicKeyFromBase58("AUp3umzCoMauG7PxM6WpATobCBzvFH3aaj2T9SD8zHz5"),
	}
	if builder.PublicKey().String() != "BiYtEZCSyZLHPj1eK2zrx5xd8AHfQoxwkQxz15ZRtMZQ" {
		t.Fatal("wrong builder")
	}
	for i, symbol := range []string{"INK", "LENS", "ECHO"} {
		config, mint := signer(t, dir, symbol+"-config"), signer(t, dir, symbol+"-mint")
		m := Market{Builder: builder.PublicKey(), Artist: treasury, Config: config.PublicKey(), Mint: mint.PublicKey(), QuoteMint: quotes[i]}
		b, e := json.Marshal(m)
		check(t, e)
		t.Log(string(b))
		a, e := s.RPC.GetMultipleAccounts(ctx, m.Config, m.Mint)
		check(t, e)
		if a.Value[0] == nil {
			ix, e := s.ConfigInstructions(ctx, m)
			check(t, e)
			send(t, ctx, s.RPC, symbol+" config", ix, builder, config)
		}
		if a.Value[1] == nil {
			ix, e := s.PoolInstructions(ctx, m, []string{"Ink", "Lens", "Echo"}[i], symbol, "http://localhost:3000/"+symbol+".json")
			check(t, e)
			send(t, ctx, s.RPC, symbol+" pool", ix, builder, mint)
		}
		v, e := s.Inspect(ctx, m)
		check(t, e)
		if v.Symbol != symbol || v.Config.QuoteMint != quotes[i] || v.Pool.Creator != m.Builder {
			t.Fatal("incorrect pool")
		}
		pool, e := m.Pool()
		check(t, e)
		res, e := s.RPC.GetAccountInfoWithOpts(ctx, pool, &rpc.GetAccountInfoOpts{Commitment: rpc.CommitmentConfirmed})
		check(t, e)
		t.Log(symbol, m.ParentSymbol(), pool, res.Context.Slot)
	}
}

// TestGraduateParents completes the existing native curves and verifies the resulting positions.
func TestGraduateParents(t *testing.T) {
	if os.Getenv("CANON_GRADUATE_PARENTS") != "1" {
		t.Skip("explicit Devnet run only")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	s, e := Open(ctx, "https://api.devnet.solana.com")
	check(t, e)
	defer s.Close()
	r := s.RPC
	rows := []Market{
		{Builder: solana.MustPublicKeyFromBase58("BiYtEZCSyZLHPj1eK2zrx5xd8AHfQoxwkQxz15ZRtMZQ"), Artist: solana.MustPublicKeyFromBase58("7yzgiPKtttSLWuP7bHqVgh4pTprqEyGg2VfN9mpWEVBR"), Config: solana.MustPublicKeyFromBase58("2RqChhE2d55g81cUvtgizyhxnBDSLzqxP9Y4NyKoEuqk"), Mint: solana.MustPublicKeyFromBase58("4R5fUdm2hiVJWEtdDBaeUDoC28bbqRHQFcrbkGBEkDNE")},
		{Builder: solana.MustPublicKeyFromBase58("BiYtEZCSyZLHPj1eK2zrx5xd8AHfQoxwkQxz15ZRtMZQ"), Artist: solana.MustPublicKeyFromBase58("7yzgiPKtttSLWuP7bHqVgh4pTprqEyGg2VfN9mpWEVBR"), Config: solana.MustPublicKeyFromBase58("4pr5284fdWHVF5c16px1d9hZ2Y4onhq51QmqTzEa5AQq"), Mint: solana.MustPublicKeyFromBase58("5qRrmr76HHngg825tMyz5XJbGntKoZDQT2LCTeHRfDbD")},
	}
	home, e := os.UserHomeDir()
	check(t, e)
	root := filepath.Join(home, ".config/solana")
	builder, e := solana.PrivateKeyFromSolanaKeygenFile(filepath.Join(root, "id.json"))
	check(t, e)
	for i, symbol := range []string{"NOTES", "PROOF"} {
		m := rows[i]
		if builder.PublicKey() != m.Builder || parents[m.Mint] != symbol || m.quote() != solana.WrappedSol {
			t.Fatal("unexpected native market")
		}
		dir := filepath.Join(root, "canon-parents-01", symbol)
		check(t, os.MkdirAll(dir, 0700))
		pool, e := m.Pool()
		check(t, e)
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

		v, e := s.Inspect(ctx, m)
		check(t, e)
		if v.Config.MigrationQuoteThreshold != threshold {
			t.Fatal("unexpected target")
		}
		if v.Pool.QuoteReserve < threshold && v.Pool.IsMigrated == 0 {
			if done("fill") {
				t.Fatal("review previous fill")
			}
			p, e := s.Prepare(ctx, Order{Mint: m.Mint, Wallet: m.Builder, Side: "buy", Mode: "partialFill", Amount: "102000000"})
			check(t, e)
			if p.Quote.In > 102000000 || p.Quote.Out == 0 || p.Quote.Venue != "dbc" {
				t.Fatal("invalid quote")
			}
			t.Log(symbol, p.Quote.In, p.Quote.Out)
			tx, e := solana.TransactionFromBase64(p.Transaction)
			check(t, e)
			meta := submit("fill", tx, builder)
			if meta.PreBalances[0]-meta.PostBalances[0] != p.Quote.In+p.Quote.Rent+p.Quote.Fee {
				t.Fatal("wallet delta mismatch")
			}
			v, e = s.Inspect(ctx, m)
			check(t, e)
		}
		if v.Pool.IsMigrated == 0 && !done("migration") {
			if v.Pool.QuoteReserve < threshold || v.Pool.QuoteReserve > threshold+10 {
				t.Fatal("unexpected reserve")
			}
			a, b := signer(t, dir, "first"), signer(t, dir, "second")
			ix, e := s.DBC.MigrateToDammV2(ctx, sdk.MigrateToDammV2Params{Pool: pool, Payer: m.Builder, FirstPositionMint: a.PublicKey(), SecondPositionMint: b.PublicKey()})
			check(t, e)
			submit("migration", build(ix), builder, a, b)
			time.Sleep(17 * time.Second)
		}
		proof, e := s.VerifyLocks(ctx, m, solana.MustSignatureFromBase58(signature("migration")))
		check(t, e)
		t.Log(symbol, "locked", proof.Pool, proof.Total, proof.Slot)
	}
}
