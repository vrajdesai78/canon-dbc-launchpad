package launch

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	sdk "github.com/MeteoraAg/dbc-go/instructions"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

type ecosystemReceipt struct {
	Market            Market
	Name, Symbol, URI string
	Steps             map[string]solana.Signature
	Target            uint64
	Locks             *LockProof
}

// TestSeedEcosystems is opt-in. Keep the per-step signature journal outside the repo.
// canon-ecosystems-02 records the public HTTPS metadata launches. Do not reuse canon-ecosystems-01.
// On ambiguous submission, inspect the recorded signature before continuing.
func TestSeedEcosystems(t *testing.T) {
	mode := os.Getenv("CANON_ECOSYSTEMS")
	if mode != "seed" && mode != "verify" {
		t.Skip("explicit Devnet seed or verification only")
	}
	home, e := os.UserHomeDir()
	check(t, e)
	root := filepath.Join(home, ".config/solana", "canon-ecosystems-02")
	check(t, os.MkdirAll(root, 0700))
	key, e := solana.PrivateKeyFromSolanaKeygenFile(filepath.Join(home, ".config/solana/id.json"))
	check(t, e)
	if key.PublicKey().String() != "BiYtEZCSyZLHPj1eK2zrx5xd8AHfQoxwkQxz15ZRtMZQ" {
		t.Fatal("unexpected payer")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 35*time.Minute)
	defer cancel()
	s, e := Open(ctx, "https://api.devnet.solana.com")
	check(t, e)
	defer s.Close()
	r := s.RPC
	rows := []ecosystemReceipt{}
	for i, item := range [][2]string{{"MET", "Meteora"}, {"JUP", "Jupiter"}, {"KMNO", "Kamino"}, {"BONK", "Bonk"}, {"DRIP", "Meteor Supply"}, {"GUILD", "LP Guild"}, {"ARMY", "CatArmy"}, {"JPD", "Jupiter Dispatch"}, {"GUARD", "Liquidation Guard"}, {"YLAB", "YieldLab"}, {"BREW", "BonkBrew"}, {"ARCADE", "Bonk Arcade"}} {
		sym, name := item[0], item[1]
		dir := filepath.Join(root, sym)
		check(t, os.MkdirAll(dir, 0700))
		cfg, mint := signer(t, dir, "config"), signer(t, dir, "mint")
		m := Market{Builder: key.PublicKey(), Artist: treasury, Config: cfg.PublicKey(), Mint: mint.PublicKey()}
		if i < 4 {
			parents[m.Mint] = sym
		} else {
			m.QuoteMint = rows[(i-4)/2].Market.Mint
		}
		rows = append(rows, ecosystemReceipt{Market: m, Name: name, Symbol: sym, URI: "https://canon.vrajdesai.dev/ecosystems/" + sym + ".json", Steps: map[string]solana.Signature{}})
	}
	pub := func() {
		data, e := json.MarshalIndent(rows, "", "  ")
		check(t, e)
		check(t, os.WriteFile(filepath.Join(root, "public.json"), data, 0600))
	}
	pub()
	s.Studio = &Studio{}
	for _, row := range rows {
		s.Studio.markets = append(s.Studio.markets, row.Market)
	}
	for i := range rows {
		row := &rows[i]
		m, sym := row.Market, row.Symbol
		dir := filepath.Join(root, sym)
		pool, e := m.Pool()
		check(t, e)
		t.Log(sym, m.Mint, pool)
		step := func(id string, build func() (*solana.Transaction, []solana.PrivateKey)) {
			path := filepath.Join(dir, id+".sig")
			data, err := os.ReadFile(path)
			if os.IsNotExist(err) && mode == "seed" {
				tx, extra := build()
				keys := append([]solana.PrivateKey{key}, extra...)
				_, e := tx.Sign(func(k solana.PublicKey) *solana.PrivateKey {
					for j := range keys {
						if k == keys[j].PublicKey() {
							return &keys[j]
						}
					}
					return nil
				})
				check(t, e)
				data = []byte(tx.Signatures[0].String())
				f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
				check(t, e)
				_, e = f.Write(data)
				check(t, e)
				check(t, f.Sync())
				check(t, f.Close())
				t.Log(sym, id, string(data))
				_, e = r.SendTransactionWithOpts(ctx, tx, rpc.TransactionOpts{PreflightCommitment: rpc.CommitmentConfirmed})
				check(t, e)
				time.Sleep(2 * time.Second)
			} else {
				check(t, err)
			}
			sig, e := solana.SignatureFromBase58(string(data))
			check(t, e)
			row.Steps[id] = sig
			for tries := 0; tries < 15; tries++ {
				status, e := r.GetSignatureStatuses(ctx, true, sig)
				if e != nil {
					time.Sleep(4 * time.Second)
					continue
				}
				a := status.Value[0]
				if a != nil && a.Err != nil {
					t.Fatal(sym, id, "failed", a.Err)
				}
				if a != nil && (a.ConfirmationStatus == rpc.ConfirmationStatusFinalized || mode == "seed" && a.ConfirmationStatus == rpc.ConfirmationStatusConfirmed) {
					return
				}
				time.Sleep(2 * time.Second)
			}
			t.Fatal(sym, id, "check receipt")
		}
		build := func(ix []solana.Instruction, err error) *solana.Transaction {
			check(t, err)
			h, e := r.GetLatestBlockhash(ctx, rpc.CommitmentConfirmed)
			check(t, e)
			tx, e := solana.NewTransaction(ix, h.Value.Blockhash, solana.TransactionPayer(m.Builder))
			check(t, e)
			return tx
		}
		step("config", func() (*solana.Transaction, []solana.PrivateKey) {
			return build(s.ConfigInstructions(ctx, m)), []solana.PrivateKey{signer(t, dir, "config")}
		})
		step("pool", func() (*solana.Transaction, []solana.PrivateKey) {
			return build(s.PoolInstructions(ctx, m, row.Name, sym, row.URI)), []solana.PrivateKey{signer(t, dir, "mint")}
		})
		time.Sleep(time.Second)
		v, e := s.Inspect(ctx, m)
		check(t, e)
		if v.Name != row.Name || v.Symbol != sym || v.URI != row.URI {
			t.Fatal("metadata mismatch")
		}
		row.Target = v.Config.MigrationQuoteThreshold
		if i < 4 {
			buy := func(o Order, max uint64) (*solana.Transaction, []solana.PrivateKey) {
				o.Wallet = m.Builder
				o.Mint = m.Mint
				o.Side = "buy"
				o.Amount = "102000000"
				var p Prepared
				var e error
				time.Sleep(3 * time.Second)
				if o.Mode == "exactIn" {
					p, e = s.dammTrade(ctx, Preview{Network: "devnet", Venue: "damm", Pool: row.Locks.Pool, Wallet: m.Builder, Mint: m.Mint, QuoteMint: solana.WrappedSol, Side: "buy", Mode: "exactIn", Requested: 102000000}, o, sdk.ExactIn, 102000000, 50)
				} else {
					p, e = s.Prepare(ctx, o)
				}
				check(t, e)
				if p.Quote.In > max || p.Quote.Out == 0 || p.Quote.Fee+p.Quote.Rent > 2500000 || p.Quote.QuoteMint != solana.WrappedSol {
					t.Fatal("unexpected buy")
				}
				tx, e := solana.TransactionFromBase64(p.Transaction)
				check(t, e)
				return tx, nil
			}
			step("fill", func() (*solana.Transaction, []solana.PrivateKey) { return buy(Order{Mode: "partialFill"}, 102000000) })
			step("migration", func() (*solana.Transaction, []solana.PrivateKey) {
				a, b := signer(t, dir, "first"), signer(t, dir, "second")
				return build(s.DBC.MigrateToDammV2(ctx, sdk.MigrateToDammV2Params{Pool: pool, Payer: m.Builder, FirstPositionMint: a.PublicKey(), SecondPositionMint: b.PublicKey()})), []solana.PrivateKey{a, b}
			})
			for tries := 0; tries < 10; tries++ {
				proof, e := s.VerifyLocks(ctx, m, row.Steps["migration"])
				if e == nil {
					row.Locks = &proof
					break
				}
				if tries == 9 {
					t.Fatal(e)
				}
				time.Sleep(3 * time.Second)
			}
			t.Log(sym, "locked", row.Locks.Pool)
			step("depth", func() (*solana.Transaction, []solana.PrivateKey) {
				return buy(Order{Mode: "exactIn", Migration: row.Steps["migration"].String()}, 102000000)
			})
		} else if mode == "seed" {
			time.Sleep(2 * time.Second)
			v, e := s.Inspect(ctx, m)
			check(t, e)
			if v.Config.MigrationQuoteThreshold != row.Target {
				t.Fatal("stored threshold changed", sym, v.Config.MigrationQuoteThreshold, row.Target)
			}
		}
		t.Log(sym, "verified", row.Target)
		pub()
		time.Sleep(4 * time.Second)
	}
}
