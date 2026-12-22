package launch

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

// TestChildTrades exercises the three existing child curves with a fixed Devnet budget.
// A recorded signature is checked, never resubmitted, even after an interrupted run.
func TestChildTrades(t *testing.T) {
	if os.Getenv("CANON_CHILD_TRADES") != "1" {
		t.Skip("explicit Devnet trades only")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	s, e := Open(ctx, "https://api.devnet.solana.com")
	check(t, e)
	defer s.Close()
	home, e := os.UserHomeDir()
	check(t, e)
	root := filepath.Join(home, ".config/solana")
	dir := filepath.Join(root, "canon-parents-01", "child-trades")
	check(t, os.MkdirAll(dir, 0700))
	builder, e := solana.PrivateKeyFromSolanaKeygenFile(filepath.Join(root, "id.json"))
	check(t, e)
	buyer, e := solana.PrivateKeyFromSolanaKeygenFile(filepath.Join(root, "canon-devnet-01a28952", "buyer.json"))
	check(t, e)
	if buyer.PublicKey().String() != "2KiGq47z3erbVyojKm8xFTDAtmA2EDNXFCUFbyskdSvq" || builder.PublicKey().String() != "BiYtEZCSyZLHPj1eK2zrx5xd8AHfQoxwkQxz15ZRtMZQ" {
		t.Fatal("wallet mismatch")
	}
	rows := []Market{
		{Builder: builder.PublicKey(), Artist: treasury, Config: solana.MustPublicKeyFromBase58("5jQ5eyswxX53FGszifokXuo8oWyvq9CAqnV8osaph1nF"), Mint: solana.MustPublicKeyFromBase58("FkoymzFxBRv9mX2pPwL3HpGe4639mQG9i9qqspWGkwgr"), QuoteMint: solana.MustPublicKeyFromBase58("4R5fUdm2hiVJWEtdDBaeUDoC28bbqRHQFcrbkGBEkDNE")},
		{Builder: builder.PublicKey(), Artist: treasury, Config: solana.MustPublicKeyFromBase58("9r3J3tW8RKFRyk7r7Pdtqz4rEAfoowtbWogGLMESoE2v"), Mint: solana.MustPublicKeyFromBase58("BRK6kPXpS4sMuxQZM3YXhVAnN4U59uNN2DPhqjxxwknT"), QuoteMint: solana.MustPublicKeyFromBase58("5qRrmr76HHngg825tMyz5XJbGntKoZDQT2LCTeHRfDbD")},
		{Builder: builder.PublicKey(), Artist: treasury, Config: solana.MustPublicKeyFromBase58("D78FLCajxaNxo5ScuBp2kzTETm4E7ZkuBwWgMLZfrYA2"), Mint: solana.MustPublicKeyFromBase58("938TWntug5KqmCXnikzTXpcHF8MLgbQ8kU43YPsNZr8m"), QuoteMint: solana.MustPublicKeyFromBase58("AUp3umzCoMauG7PxM6WpATobCBzvFH3aaj2T9SD8zHz5")},
	}
	for i, item := range []struct {
		symbol, parent string
		key            solana.PrivateKey
		buy, sell      uint64
	}{
		{"INK", "NOTES", builder, 45, 1500}, {"LENS", "PROOF", builder, 80, 2500}, {"ECHO", "CANON", buyer, 120, 4000},
	} {
		m := rows[i]
		wallet := item.key.PublicKey()
		v, e := s.Inspect(ctx, m)
		check(t, e)
		if v.Symbol != item.symbol || m.ParentSymbol() != item.parent || v.Pool.IsMigrated != 0 {
			t.Fatal("unexpected pair")
		}
		var held uint64
		for _, side := range []string{"buy", "sell"} {
			n := item.buy * 1000000
			if side == "sell" {
				n = item.sell * 1000000
				if n >= held {
					t.Fatal("must leave circulating balance")
				}
			}
			id := item.symbol + "-" + side
			file := filepath.Join(dir, id+".json")
			var rec struct {
				Signature          solana.Signature
				In, Out, Fee, Rent uint64
			}
			data, e := os.ReadFile(file)
			if errors.Is(e, os.ErrNotExist) {
				if side == "buy" && v.Pool.QuoteReserve != 0 {
					t.Fatal("expected untouched curve")
				}
				time.Sleep(2 * time.Second)
				p, e := s.Prepare(ctx, Order{Mint: m.Mint, Wallet: wallet, Side: side, Mode: "exactIn", Amount: strconv.FormatUint(n, 10)})
				check(t, e)
				q := p.Quote
				if q.In != n || q.Out == 0 || q.QuoteMint != m.QuoteMint || q.Venue != "dbc" || q.Wallet != wallet || q.Mint != m.Mint || q.Rent+q.Fee > 2500000 {
					t.Fatal("unexpected quote")
				}
				tx, e := solana.TransactionFromBase64(p.Transaction)
				check(t, e)
				if len(p.Signers) != 1 || p.Signers[0] != wallet {
					t.Fatal("unexpected signers")
				}
				_, e = tx.Sign(func(k solana.PublicKey) *solana.PrivateKey {
					if k == wallet {
						return &item.key
					}
					return nil
				})
				check(t, e)
				rec.Signature = tx.Signatures[0]
				rec.In, rec.Out, rec.Fee, rec.Rent = q.In, q.Out, q.Fee, q.Rent
				f, e := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
				check(t, e)
				check(t, json.NewEncoder(f).Encode(rec))
				check(t, f.Sync())
				check(t, f.Close())
				t.Log(id, "submit", rec.Signature)
				sig, e := s.RPC.SendTransactionWithOpts(ctx, tx, rpc.TransactionOpts{PreflightCommitment: rpc.CommitmentConfirmed})
				check(t, e)
				if sig != rec.Signature {
					t.Fatal("signature mismatch")
				}
			} else {
				check(t, e)
				check(t, json.Unmarshal(data, &rec))
			}
			var meta *rpc.TransactionMeta
			for tries := 0; tries < 12; tries++ {
				time.Sleep(2 * time.Second)
				result, e := s.RPC.GetTransaction(ctx, rec.Signature, &rpc.GetTransactionOpts{Encoding: solana.EncodingBase64, Commitment: rpc.CommitmentConfirmed})
				if errors.Is(e, rpc.ErrNotFound) {
					continue
				}
				check(t, e)
				meta = result.Meta
				break
			}
			if meta == nil || meta.Err != nil || meta.Fee != rec.Fee || meta.PreBalances[0]-meta.PostBalances[0] != rec.Fee+rec.Rent || rec.In != n {
				t.Fatal("check recorded transaction", id)
			}
			delta := func(mint solana.PublicKey) int64 {
				balance := func(rows []rpc.TokenBalance) int64 {
					var sum int64
					for _, b := range rows {
						if b.Owner != nil && *b.Owner == wallet && b.Mint == mint {
							amount, e := strconv.ParseInt(b.UiTokenAmount.Amount, 10, 64)
							check(t, e)
							sum += amount
						}
					}
					return sum
				}
				return balance(meta.PostTokenBalances) - balance(meta.PreTokenBalances)
			}
			base, quote := int64(rec.Out), -int64(n)
			if side == "sell" {
				base, quote = -int64(n), int64(rec.Out)
			}
			if delta(m.Mint) != base || delta(m.QuoteMint) != quote {
				t.Fatal("swap differs from quote")
			}
			held = uint64(int64(held) + base)
			t.Log(id, "matched", rec.Signature, rec.In, rec.Out, rec.Rent, rec.Fee)
		}
		v, e = s.Inspect(ctx, m)
		check(t, e)
		if v.Issued-v.Pool.BaseReserve != held || v.Pool.QuoteReserve == 0 {
			t.Fatal("circulation mismatch")
		}
		t.Log(item.symbol, "circulation", held)
		time.Sleep(3 * time.Second)
	}
}
