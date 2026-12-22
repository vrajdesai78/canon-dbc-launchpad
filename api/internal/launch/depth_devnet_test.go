package launch

import (
	"encoding/binary"
	"encoding/json"
	"github.com/MeteoraAg/dbc-go/helpers"
	sdk "github.com/MeteoraAg/dbc-go/instructions"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// TestParentDepth buys at most once per mint per receipt directory.
func TestParentDepth(t *testing.T) {
	dir := os.Getenv("CANON_DEPTH_DIR")
	if !filepath.IsAbs(dir) {
		t.Skip("explicit Devnet receipt directory required")
	}
	ctx := t.Context()
	s, e := Open(ctx, "https://api.devnet.solana.com")
	check(t, e)
	defer s.Close()
	home, e := os.UserHomeDir()
	check(t, e)
	rows, e := Catalog()
	check(t, e)
	wallet := rows[0].Builder
	const n = 102_000_000
	for _, mint := range []solana.PublicKey{tide, solana.MustPublicKeyFromBase58("4R5fUdm2hiVJWEtdDBaeUDoC28bbqRHQFcrbkGBEkDNE"), solana.MustPublicKeyFromBase58("5qRrmr76HHngg825tMyz5XJbGntKoZDQT2LCTeHRfDbD"), solana.MustPublicKeyFromBase58("AUp3umzCoMauG7PxM6WpATobCBzvFH3aaj2T9SD8zHz5")} {
		t.Run(parents[mint], func(t *testing.T) {
			if parents[mint] == "" {
				t.Fatal("unknown mint")
			}
			pool, e := helpers.FindDammV2PoolPDA(solana.MustPublicKeyFromBase58(dammConfig), mint, solana.WrappedSol)
			check(t, e)
			path := filepath.Join(dir, mint.String()+".json")
			var rec struct {
				Sig            solana.Signature
				Out, Rent, Fee uint64
			}
			b, e := os.ReadFile(path)
			if os.IsNotExist(e) {
				q := Preview{Network: "devnet", Venue: "damm", Pool: pool, Wallet: wallet, Mint: mint, QuoteMint: solana.WrappedSol, Side: "buy", Mode: "exactIn", Requested: n}
				p, e := s.dammTrade(ctx, q, Order{}, sdk.ExactIn, n, 50)
				check(t, e)
				q = p.Quote
				if q.In != n || q.Out == 0 || q.Min == 0 || q.Fee+q.Rent > 2500000 || len(p.Signers) != 1 || p.Signers[0] != wallet {
					t.Fatal("unexpected buy")
				}
				t.Log("simulated", q.In, q.Out, q.Min, q.Fee, q.Rent)
				if os.Getenv("CANON_DEPTH_BUY") != "102000000" {
					return
				}
				key, e := solana.PrivateKeyFromSolanaKeygenFile(filepath.Join(home, ".config/solana/id.json"))
				check(t, e)
				if key.PublicKey() != wallet {
					t.Fatal("unexpected payer")
				}
				tx, e := solana.TransactionFromBase64(p.Transaction)
				check(t, e)
				_, e = tx.Sign(func(k solana.PublicKey) *solana.PrivateKey {
					if k == wallet {
						return &key
					}
					return nil
				})
				check(t, e)
				rec.Sig, rec.Out, rec.Rent, rec.Fee = tx.Signatures[0], q.Out, q.Rent, q.Fee
				f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
				check(t, e)
				check(t, json.NewEncoder(f).Encode(rec))
				check(t, f.Sync())
				check(t, f.Close())
				t.Log("submit", rec.Sig)
				_, e = s.RPC.SendTransactionWithOpts(ctx, tx, rpc.TransactionOpts{PreflightCommitment: rpc.CommitmentConfirmed})
				check(t, e)
			} else {
				check(t, e)
				check(t, json.Unmarshal(b, &rec))
			}
			for i := 0; i < 25; i++ {
				r, e := s.RPC.GetTransaction(ctx, rec.Sig, &rpc.GetTransactionOpts{Encoding: solana.EncodingBase64, Commitment: rpc.CommitmentFinalized})
				if e == rpc.ErrNotFound {
					time.Sleep(2 * time.Second)
					continue
				}
				check(t, e)
				a := r.Meta
				if a == nil || a.Err != nil || a.Fee != rec.Fee || a.PreBalances[0]-a.PostBalances[0] != n+rec.Fee+rec.Rent {
					t.Fatal("payer mismatch")
				}
				balance := func(list []rpc.TokenBalance) uint64 {
					for _, v := range list {
						if v.Owner != nil && *v.Owner == wallet && v.Mint == mint {
							amount, e := strconv.ParseUint(v.UiTokenAmount.Amount, 10, 64)
							check(t, e)
							return amount
						}
					}
					return 0
				}
				if balance(a.PostTokenBalances)-balance(a.PreTokenBalances) != rec.Out {
					t.Fatal("output mismatch")
				}
				t.Log("finalized", r.Slot, rec.Sig, rec.Out)
				return
			}
			t.Fatal("check pending receipt")
		})
	}
}

func TestParentConfigSimulation(t *testing.T) {
	if os.Getenv("CHECK_GRADUATION") != "1" {
		t.Skip("read-only Devnet")
	}
	ctx := t.Context()
	s, e := Open(ctx, "https://api.devnet.solana.com")
	check(t, e)
	defer s.Close()
	rows, e := Catalog()
	check(t, e)
	for mint, name := range parents {
		t.Run(name, func(t *testing.T) {
			time.Sleep(4 * time.Second)
			m := Market{Builder: rows[0].Builder, Artist: treasury, QuoteMint: mint, Config: solana.NewWallet().PublicKey(), Mint: solana.NewWallet().PublicKey()}
			ix, e := s.ConfigInstructions(ctx, m)
			check(t, e)
			data, e := ix[0].Data()
			check(t, e)
			target := binary.LittleEndian.Uint64(data[45:53])
			t.Log("encoded target", target)
			h, e := s.RPC.GetLatestBlockhash(ctx, rpc.CommitmentConfirmed)
			check(t, e)
			tx, e := solana.NewTransaction(ix, h.Value.Blockhash, solana.TransactionPayer(m.Builder))
			check(t, e)
			res, e := s.RPC.SimulateTransactionWithOpts(ctx, tx, &rpc.SimulateTransactionOpts{Commitment: rpc.CommitmentConfirmed})
			check(t, e)
			if res.Value.Err != nil {
				t.Fatal(res.Value.Err, res.Value.Logs)
			}
			n, e := s.simulateTarget(ctx, m, 100_000_000)
			check(t, e)
			if n == 0 || n != target {
				t.Fatal("exact output mismatch", n)
			}
			t.Log("config accepted", res.Context.Slot, n)
		})
	}
}
