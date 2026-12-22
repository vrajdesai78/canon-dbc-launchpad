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

// TestChildClaims settles the initial curve fees once and verifies wallet and mint deltas.
func TestChildClaims(t *testing.T) {
	if os.Getenv("CANON_CHILD_CLAIMS") != "1" {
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
	dir := filepath.Join(root, "canon-parents-01", "child-claims")
	check(t, os.MkdirAll(dir, 0700))
	builder, e := solana.PrivateKeyFromSolanaKeygenFile(filepath.Join(root, "id.json"))
	check(t, e)

	partner, e := solana.PrivateKeyFromSolanaKeygenFile(filepath.Join(root, "canon-reef-01", "partner.json"))
	check(t, e)
	rows := []Market{
		{Builder: builder.PublicKey(), Artist: treasury, Config: solana.MustPublicKeyFromBase58("5jQ5eyswxX53FGszifokXuo8oWyvq9CAqnV8osaph1nF"), Mint: solana.MustPublicKeyFromBase58("FkoymzFxBRv9mX2pPwL3HpGe4639mQG9i9qqspWGkwgr"), QuoteMint: solana.MustPublicKeyFromBase58("4R5fUdm2hiVJWEtdDBaeUDoC28bbqRHQFcrbkGBEkDNE")},
		{Builder: builder.PublicKey(), Artist: treasury, Config: solana.MustPublicKeyFromBase58("9r3J3tW8RKFRyk7r7Pdtqz4rEAfoowtbWogGLMESoE2v"), Mint: solana.MustPublicKeyFromBase58("BRK6kPXpS4sMuxQZM3YXhVAnN4U59uNN2DPhqjxxwknT"), QuoteMint: solana.MustPublicKeyFromBase58("5qRrmr76HHngg825tMyz5XJbGntKoZDQT2LCTeHRfDbD")},
		{Builder: builder.PublicKey(), Artist: treasury, Config: solana.MustPublicKeyFromBase58("D78FLCajxaNxo5ScuBp2kzTETm4E7ZkuBwWgMLZfrYA2"), Mint: solana.MustPublicKeyFromBase58("938TWntug5KqmCXnikzTXpcHF8MLgbQ8kU43YPsNZr8m"), QuoteMint: solana.MustPublicKeyFromBase58("AUp3umzCoMauG7PxM6WpATobCBzvFH3aaj2T9SD8zHz5")},
	}
	for i, name := range []string{"INK", "LENS", "ECHO"} {
		m := rows[i]
		if builder.PublicKey() != m.Builder || partner.PublicKey() != treasury || m.Artist != treasury || m.ParentSymbol() != []string{"NOTES", "PROOF", "CANON"}[i] {
			t.Fatal("wrong market")
		}
		supplyNow := func() uint64 {
			r, e := s.RPC.GetTokenSupply(ctx, m.QuoteMint, rpc.CommitmentConfirmed)
			check(t, e)
			n, e := strconv.ParseUint(r.Value.Amount, 10, 64)
			check(t, e)
			return n
		}
		for j, role := range []string{"builder", "treasury"} {
			key := []solana.PrivateKey{builder, partner}[j]
			wallet := key.PublicKey()
			id := name + "-" + role
			gross := [][2]uint64{{337884, 84472}, {605029, 151258}, {934924, 233731}}[i][j]
			burn := uint64(0)
			if j == 1 {
				burn = gross / 2
			}
			file := filepath.Join(dir, id+".json")
			var rec struct {
				Signature              solana.Signature
				Before, Out, Fee, Rent uint64
			}
			data, e := os.ReadFile(file)
			if errors.Is(e, os.ErrNotExist) {

				time.Sleep(2 * time.Second)
				rec.Before = supplyNow()
				p, e := s.PrepareClaim(ctx, Claim{Mint: m.Mint, Wallet: wallet, Role: role, Source: "dbc"})
				check(t, e)
				q := p.Quote
				if q.Out != gross || q.Burn != burn || q.QuoteMint != m.QuoteMint || q.Wallet != wallet || q.Rent+q.Fee > 2500000 {
					t.Fatal("unexpected quote", q)
				}
				tx, e := solana.TransactionFromBase64(p.Transaction)
				check(t, e)
				if len(p.Signers) != 1 || p.Signers[0] != wallet {
					t.Fatal("unexpected signers")
				}
				_, e = tx.Sign(func(k solana.PublicKey) *solana.PrivateKey {
					if k == wallet {
						return &key
					}
					return nil
				})
				check(t, e)
				rec.Signature = tx.Signatures[0]
				rec.Out, rec.Fee, rec.Rent = q.Out, q.Fee, q.Rent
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
			if meta == nil || meta.Err != nil || meta.Fee != rec.Fee || meta.PreBalances[0]-meta.PostBalances[0] != rec.Fee+rec.Rent || rec.Out != gross {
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

			after := supplyNow()
			if delta(m.QuoteMint) != int64(gross-burn) || delta(m.Mint) != 0 || rec.Before-after != burn {
				t.Fatal("claim or supply mismatch", id)
			}
			t.Log(id, "matched", rec.Signature, gross, burn, rec.Before, after)
		}
		v, e := s.Inspect(ctx, m)
		check(t, e)
		if v.Symbol != name || v.Pool.CreatorQuoteFee != 0 || v.Pool.PartnerQuoteFee != 0 {
			t.Fatal("unsettled fees")
		}
		time.Sleep(3 * time.Second)
	}
}
