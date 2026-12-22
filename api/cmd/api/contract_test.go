package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/vrajdesai78/canon/api/internal/launch"
)

// exercise uses the production mux without starting a listener or signing transactions.
func exercise(t *testing.T, h http.Handler, path string, input any, status int, out any) {
	t.Helper()
	method := "GET"
	var raw []byte
	if input != nil {
		method = "POST"
		var err error
		raw, err = json.Marshal(input)
		require(t, err)
	}
	r := httptest.NewRequest(method, path, bytes.NewReader(raw))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != status {
		t.Fatalf("%s %s got %d want %d: %.240s", method, path, w.Code, status, w.Body.String())
	}
	if w.Header().Get("Cache-Control") != "no-store" || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		t.Fatal("missing JSON response or cache protection")
	}
	if status != 200 {
		var problem struct{ Error string }
		require(t, json.Unmarshal(w.Body.Bytes(), &problem))
		if problem.Error == "" || strings.Contains(w.Body.String(), "unsignedTransaction") {
			t.Fatal("invalid error response")
		}
	}
	if out != nil {
		require(t, json.Unmarshal(w.Body.Bytes(), out))
	}
	t.Log(method, path, status)
	if dir := os.Getenv("CANON_CONTRACT_CAPTURE"); dir != "" {
		f, err := os.CreateTemp(dir, "response-*.json")
		require(t, err)
		require(t, json.NewEncoder(f).Encode(map[string]any{"path": path, "method": strings.ToLower(method), "status": status, "input": input, "body": json.RawMessage(w.Body.Bytes())}))
		require(t, f.Close())
	}
}

// TestPublicHTTP covers liveness, the signed journal, replay and malformed requests.
func TestPublicHTTP(t *testing.T) {
	journal, err := launch.OpenStudio(filepath.Join(t.TempDir(), "studio.json"))
	require(t, err)
	h := handler(&launch.Service{Studio: journal})
	var health map[string]string
	exercise(t, h, "/health", nil, 200, &health)
	if health["network"] != "devnet" || health["preset"] != "canon-v1" {
		t.Fatal(health)
	}
	var entries []launch.StudioEntry
	exercise(t, h, "/v1/studio", nil, 200, &entries)
	if entries == nil || len(entries) != 0 {
		t.Fatal("expected empty array")
	}
	artist := solana.NewWallet()
	msg := fmt.Sprintf("Canon v1 • Solana Devnet • Public record • 80%% builder / 20%% artist\n"+`{
  "action": "original",
  "wallet": "%s",
  "parent": "",
  "title": "Test work",
  "details": "Credit the artist",
  "url": "https://example.org/work",
  "symbol": "",
  "config": "",
  "mint": "",
  "deadline": ""
}`, artist.PublicKey())
	sig, err := artist.PrivateKey.Sign([]byte(msg))
	require(t, err)
	body := map[string]string{"message": msg, "signature": sig.String()}
	exercise(t, h, "/v1/studio", body, 200, &entries)
	if len(entries) != 1 || len(entries[0].ID) != 64 || entries[0].Message != msg {
		t.Fatal("missing signed entry")
	}
	exercise(t, h, "/v1/studio", body, 422, nil)
	body["message"] = strings.Replace(msg, "Test work", "Altered", 1)
	exercise(t, h, "/v1/studio", body, 422, nil)
	exercise(t, h, "/v1/studio", nil, 200, &entries)
	if len(entries) != 1 {
		t.Fatal("rejection changed journal")
	}
	for _, path := range []string{"studio", "launch/config", "launch/pool", "launch/inspect", "launch/locks", "quote", "buy", "sell", "fees/claim"} {
		exercise(t, h, "/v1/"+path, map[string]int{"unknown": 1}, 400, nil)
	}
	exercise(t, h, "/v1/launch/config", map[string]string{}, 422, nil)
	exercise(t, h, "/v1/launch/locks", map[string]string{"migration": "bad"}, 422, nil)
	exercise(t, h, "/v1/launch/pool", map[string]string{"name": strings.Repeat("x", 33)}, 422, nil)
	exercise(t, h, "/v1/buy", map[string]string{"quoteId": "absent"}, 409, nil)
	exercise(t, h, "/v1/sell", map[string]string{"quoteId": "absent"}, 409, nil)
}

// TestDevnetContract exercises all chain-dependent endpoints using public addresses only.
// It simulates transactions and never broadcasts. The launch simulations are independent.
func TestDevnetContract(t *testing.T) {
	endpoint := os.Getenv("CANON_VERIFY_RPC")
	if endpoint == "" {
		t.Skip("set CANON_VERIFY_RPC to a Devnet endpoint")
	}
	const fixtureOrigin = "https://canon.vrajdesai.dev"
	t.Setenv("CANON_METADATA_ORIGIN", fixtureOrigin)
	s, err := launch.Open(t.Context(), endpoint)
	require(t, err)
	defer s.Close()
	s.Studio, err = launch.OpenStudio(filepath.Join(t.TempDir(), "studio.json"))
	require(t, err)
	h := handler(s)
	var catalog struct {
		Projects []struct{ Mint string }
		Unread   []any
	}
	raw, err := os.ReadFile("../../testdata/devnet.json")
	require(t, err)
	var fixture map[string]string
	require(t, json.Unmarshal(raw, &fixture))
	rows, err := launch.Catalog()
	require(t, err)
	buyer := rows[4].Builder.String()
	t.Run("catalog", func(t *testing.T) {
		exercise(t, h, "/v1/projects", nil, 200, &catalog)
		if len(catalog.Projects) != len(rows) || len(catalog.Unread) != 0 {
			t.Fatalf("partial catalog: %v", catalog.Unread)
		}
	})
	t.Run("listing", func(t *testing.T) {
		time.Sleep(12 * time.Second)
		exercise(t, h, "/v1/launch/list", map[string]string{"builder": rows[4].Builder.String(), "artist": rows[4].Artist.String(), "mint": rows[4].Mint.String(), "config": rows[4].Config.String(), "quoteMint": rows[4].QuoteMint.String()}, 200, nil)
		exercise(t, h, "/v1/history/"+rows[4].Mint.String(), nil, 200, nil)
	})
	t.Run("evidence", func(t *testing.T) {
		time.Sleep(12 * time.Second)
		var item map[string]any
		exercise(t, h, "/v1/launch/inspect", fixture, 200, &item)
		if item["status"] != "graduated" || item["mint"] != fixture["mint"] || item["approval"] != "unchecked" {
			t.Fatal("unexpected trial")
		}
		var proof launch.LockProof
		exercise(t, h, "/v1/launch/locks", fixture, 200, &proof)
		if proof.Builder.Owner.String() != fixture["builder"] || proof.Artist.Owner.String() != fixture["artist"] {
			t.Fatal("incorrect lock holders")
		}
	})
	for _, step := range []string{"config", "pool"} {
		t.Run(step, func(t *testing.T) {
			time.Sleep(5 * time.Second)
			params := map[string]string{"name": "Smoke", "symbol": "SMK", "uri": "https://example.org/metadata.json"}
			for k, v := range fixture {
				if k != "migration" {
					params[k] = v
				}
			}
			signer := solana.NewWallet().PublicKey()
			if step == "config" {
				params["config"] = signer.String()
			} else {
				params["mint"] = signer.String()
				params["name"], params["symbol"] = "Cat Cafe", "CAFE"
				params["uri"] = fixtureOrigin + "/api/assets/bafkreieo6lrdcorgbpfvxl2wnlkrknhmhbim2z2je27cqn4bsqddkek6ty"
			}
			var result struct {
				UnsignedTransaction string
				Signers             []solana.PublicKey
			}
			exercise(t, h, "/v1/launch/"+step, params, 200, &result)
			tx, err := solana.TransactionFromBase64(result.UnsignedTransaction)
			require(t, err)
			if len(result.Signers) != 2 || result.Signers[0].String() != fixture["builder"] || result.Signers[1] != signer || tx.Message.AccountKeys[1] != signer {
				t.Fatal("bad launch signers")
			}
			sim, err := s.RPC.SimulateTransactionWithOpts(t.Context(), tx, &rpc.SimulateTransactionOpts{Commitment: rpc.CommitmentConfirmed})
			require(t, err)
			if sim.Value.Err != nil {
				t.Fatal(sim.Value.Err)
			}
			t.Log("simulated slot", sim.Context.Slot, "debit", sim.Value.PreBalances[0]-sim.Value.PostBalances[0])
		})
	}
	for _, venue := range []string{"dbc", "damm"} {
		mint, migration := rows[4].Mint.String(), ""
		if venue == "damm" {
			mint, migration = fixture["mint"], fixture["migration"]
			buyer = "2KiGq47z3erbVyojKm8xFTDAtmA2EDNXFCUFbyskdSvq"
		}
		for _, side := range []string{"buy", "sell"} {
			t.Run(venue+"_"+side, func(t *testing.T) {
				// Space independent scenarios to stay within public Devnet RPC limits.
				time.Sleep(12 * time.Second)
				order := map[string]string{"wallet": buyer, "mint": mint, "side": side, "amount": "1000000", "migration": migration}
				if side == "sell" {
					order["amount"] = "10000000"
				}
				public := map[string]string{"mint": mint, "amount": order["amount"], "side": side}
				var preview struct{ Quote map[string]any }
				if venue == "dbc" {
					exercise(t, h, "/v1/quote/preview", public, 200, &preview)
				} else {
					exercise(t, h, "/v1/quote/preview", public, 422, nil)
				}
				var response struct {
					QuoteID   string
					Quote     launch.Preview
					ExpiresAt time.Time
				}
				exercise(t, h, "/v1/quote", order, 200, &response)
				if response.Quote.Venue != venue || response.Quote.Side != side || response.Quote.Out == 0 || response.Quote.Wallet.String() != buyer || response.Quote.Mint.String() != mint || !response.ExpiresAt.After(time.Now()) {
					t.Fatal("quote mismatch")
				}
				if venue == "dbc" {
					for _, key := range []string{"wallet", "quoteId", "networkFeeLamports", "ataRentLamports", "unsignedTransaction"} {
						if _, ok := preview.Quote[key]; ok {
							t.Fatal(key)
						}
					}
					if preview.Quote["amountIn"] != fmt.Sprint(response.Quote.In) || preview.Quote["amountOut"] != fmt.Sprint(response.Quote.Out) {
						t.Fatal("simulation mismatch")
					}
				}
				exercise(t, h, "/v1/"+side, map[string]string{"wallet": fixture["artist"], "quoteId": response.QuoteID}, 409, nil)
				build := map[string]string{"wallet": buyer, "quoteId": response.QuoteID}
				other := "buy"
				if side == "buy" {
					other = "sell"
				}
				exercise(t, h, "/v1/"+other, build, 409, nil)
				var prepared launch.Prepared
				exercise(t, h, "/v1/"+side, build, 200, &prepared)
				verifyPrepared(t, prepared, buyer)
				if !reflect.DeepEqual(prepared.Quote, response.Quote) {
					t.Fatal("changed quote")
				}
				t.Log("slot", prepared.Quote.Slot, "in", prepared.Quote.In, "out", prepared.Quote.Out)
			})
		}
	}
	for _, role := range []string{"builder", "artist"} {
		t.Run("claims_"+role, func(t *testing.T) {
			// Space independent scenarios to stay within public Devnet RPC limits.
			time.Sleep(12 * time.Second)
			for _, source := range []string{"dbc", "damm"} {
				c := map[string]string{"wallet": fixture["artist"], "mint": rows[4].Mint.String(), "source": source, "role": role}
				if source == "damm" {
					c["mint"] = fixture["mint"]
					c["migration"] = fixture["migration"]
					c["wallet"] = rows[4].Artist.String()
				}
				exercise(t, h, "/v1/fees/claim", c, 422, nil)
				if source == "damm" {
					c["wallet"] = fixture[role]
				} else if role == "builder" {
					c["wallet"] = rows[4].Builder.String()
				} else {
					c["wallet"] = rows[4].Artist.String()
				}
				var prepared launch.Prepared
				exercise(t, h, "/v1/fees/claim", c, 200, &prepared)
				verifyPrepared(t, prepared, c["wallet"])
				if prepared.Quote.Side != "claim" || prepared.Quote.Out == 0 {
					t.Fatal("unexpected payout")
				}
				time.Sleep(10 * time.Second)
			}
		})
	}
}

func verifyPrepared(t *testing.T, prepared launch.Prepared, wallet string) {
	t.Helper()
	tx, err := solana.TransactionFromBase64(prepared.Transaction)
	require(t, err)
	if prepared.Height == 0 || len(prepared.Signers) != 1 || prepared.Signers[0].String() != wallet || tx.Message.Header.NumRequiredSignatures != 1 || tx.Message.AccountKeys[0].String() != wallet || len(tx.Signatures) != 1 || tx.Signatures[0] != (solana.Signature{}) {
		t.Fatal("unexpected prepared transaction")
	}
}

// TestDevnetEstimateParity compares the public DBC route with wallet simulation
// on the seeded INK market. None of the prepared messages are signed or sent.
func TestDevnetEstimateParity(t *testing.T) {
	endpoint := os.Getenv("CANON_VERIFY_RPC")
	if endpoint == "" {
		t.Skip("set CANON_VERIFY_RPC to a Devnet endpoint")
	}
	s, err := launch.Open(t.Context(), endpoint)
	require(t, err)
	defer s.Close()
	rows, err := launch.Catalog()
	require(t, err)
	h := handler(s)
	for _, side := range []string{"buy", "sell"} {
		for _, mode := range []string{"exactIn", "partialFill", "exactOut"} {
			t.Run(side+"_"+mode, func(t *testing.T) {
				amount := "1000000"
				if mode == "partialFill" && side == "buy" {
					amount = "1100000000"
				}
				order := map[string]string{"mint": rows[4].Mint.String(), "mode": mode, "side": side, "amount": amount}
				var estimate, review struct {
					Quote       map[string]any
					QuoteID     string
					Transaction string `json:"unsignedTransaction"`
				}
				exercise(t, h, "/v1/quote/preview", order, 200, &estimate)
				if estimate.QuoteID != "" || estimate.Transaction != "" || estimate.Quote["requestedAmount"] != amount {
					t.Fatal("incorrect estimate envelope")
				}
				order["wallet"] = rows[4].Builder.String()
				exercise(t, h, "/v1/quote/preview", order, 400, nil)
				exercise(t, h, "/v1/quote", order, 200, &review)
				for _, key := range []string{"wallet", "networkFeeLamports", "ataRentLamports", "slot"} {
					delete(review.Quote, key)
				}
				delete(estimate.Quote, "slot")
				if !reflect.DeepEqual(estimate.Quote, review.Quote) {
					t.Fatal("execution or fee mismatch")
				}
				if amount == "1100000000" && estimate.Quote["amountIn"] == amount {
					t.Fatal("fixture no longer exercises partial fill")
				}
				delete(order, "wallet")
				order["mint"] = rows[0].Mint.String()
				var problem struct{ Error string }
				exercise(t, h, "/v1/quote/preview", order, 422, &problem)
				if problem.Error != "Connect for an exact DAMM quote" {
					t.Fatal("unexpected DAMM fallback")
				}
			})
			time.Sleep(7 * time.Second)
		}
	}
}
