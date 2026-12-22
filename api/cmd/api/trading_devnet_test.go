package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/vrajdesai78/canon/api/internal/launch"
)

func require(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func executeTrial(t *testing.T, ctx context.Context, s *launch.Service, key solana.PrivateKey, tx *solana.Transaction) *rpc.TransactionMeta {
	t.Helper()
	if tx.Message.Header.NumRequiredSignatures != 1 || tx.Message.AccountKeys[0] != key.PublicKey() {
		t.Fatal("unexpected signer")
	}
	_, err := tx.Sign(func(k solana.PublicKey) *solana.PrivateKey {
		if k == key.PublicKey() {
			return &key
		}
		return nil
	})
	require(t, err)
	t.Log("signature", tx.Signatures[0])
	sig, err := s.RPC.SendTransactionWithOpts(ctx, tx, rpc.TransactionOpts{PreflightCommitment: rpc.CommitmentConfirmed})
	require(t, err)
	for {
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(time.Second):
		}
		r, err := s.RPC.GetTransaction(ctx, sig, &rpc.GetTransactionOpts{Commitment: rpc.CommitmentConfirmed, Encoding: solana.EncodingBase64})
		if err != nil && ctx.Err() == nil { // Poll the known signature only. Never rebroadcast.
			continue
		}
		require(t, err)
		if r.Meta == nil || r.Meta.Err != nil {
			t.Fatal("failed transaction")
		}
		t.Log("confirmed slot", r.Slot)
		return r.Meta
	}
}

func reconcile(t *testing.T, q launch.Preview, tx *solana.Transaction, m *rpc.TransactionMeta) {
	t.Helper()
	ata, _, err := solana.FindAssociatedTokenAddress(q.Wallet, q.Mint)
	require(t, err)
	i, err := tx.Message.GetAccountIndex(ata)
	require(t, err)
	balance := func(rows []rpc.TokenBalance) uint64 {
		for _, row := range rows {
			if row.AccountIndex == i && row.Mint == q.Mint {
				n, e := strconv.ParseUint(row.UiTokenAmount.Amount, 10, 64)
				require(t, e)
				return n
			}
		}
		return 0
	}
	pre, post := balance(m.PreTokenBalances), balance(m.PostTokenBalances)
	rent := m.PostBalances[i] - m.PreBalances[i]
	before, after := m.PreBalances[0], m.PostBalances[0]+rent+m.Fee
	if m.Fee != q.Fee || rent != q.Rent {
		t.Fatal("costs changed")
	}
	switch q.Side {
	case "buy":
		if before != after+q.In || post != pre+q.Out {
			t.Fatal("buy mismatch")
		}
	case "sell":
		if post+q.In != pre || after != before+q.Out {
			t.Fatal("sell mismatch")
		}
	case "claim":
		if post != pre || after != before+q.Out {
			t.Fatal("claim mismatch")
		}
	}
	t.Log("wallet deltas match", q.Side, q.In, q.Out, "LP", q.LP, "protocol", q.Protocol, "rent", rent, "fee", m.Fee)
}

// TestDevnetHTTP exercises the real loopback HTTP handlers. Only the test wallet signs.
// Each explicitly selected step may spend test SOL. Check receipts before any retry.
func TestDevnetHTTP(t *testing.T) {
	step := os.Getenv("CANON_HTTP_STEP")
	if step == "" {
		t.Skip("explicit Devnet trial required")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	s, err := launch.Open(ctx, os.Getenv("SOLANA_RPC_URL"))
	require(t, err)
	defer s.Close()
	server := httptest.NewServer(handler(s))
	defer server.Close()
	post := func(route string, input any, want int, output any) {
		t.Helper()
		data, err := json.Marshal(input)
		require(t, err)
		res, err := server.Client().Post(server.URL+"/v1/"+route, "application/json", bytes.NewReader(data))
		require(t, err)
		defer res.Body.Close()
		if res.StatusCode != want {
			var msg any
			json.NewDecoder(res.Body).Decode(&msg)
			t.Fatalf("%s status %d %v", route, res.StatusCode, msg)
		}
		if output != nil {
			require(t, json.NewDecoder(res.Body).Decode(output))
		}
	}
	market := launch.Market{
		Builder: solana.MustPublicKeyFromBase58("BiYtEZCSyZLHPj1eK2zrx5xd8AHfQoxwkQxz15ZRtMZQ"),
		Artist:  solana.MustPublicKeyFromBase58("7yzgiPKtttSLWuP7bHqVgh4pTprqEyGg2VfN9mpWEVBR"),
		Config:  solana.MustPublicKeyFromBase58("2RqChhE2d55g81cUvtgizyhxnBDSLzqxP9Y4NyKoEuqk"),
		Mint:    solana.MustPublicKeyFromBase58("4R5fUdm2hiVJWEtdDBaeUDoC28bbqRHQFcrbkGBEkDNE"),
	}
	if step == "threshold" {
		// Simulate only. Do not sign or close the active market.
		o := launch.Order{Mint: market.Mint, Wallet: market.Builder, Side: "buy", Mode: "partialFill", Amount: "110000000"}
		var response struct {
			QuoteID string
			Quote   launch.Preview
		}
		post("quote", o, 200, &response)
		var built launch.Prepared
		post("buy", map[string]any{"wallet": o.Wallet, "quoteId": response.QuoteID}, 200, &built)
		if !reflect.DeepEqual(built.Quote, response.Quote) || built.Quote.Venue != "dbc" || built.Quote.In == 0 || built.Quote.In >= 110000000 || built.Quote.Out == 0 {
			t.Fatal("expected partial fill")
		}
		t.Logf("simulated partial fill %+v", built.Quote)
		return
	}
	raw, err := os.ReadFile("../../testdata/devnet.json")
	require(t, err)
	var migrated struct {
		launch.Market
		Migration string
	}
	require(t, json.Unmarshal(raw, &migrated))
	dir := os.Getenv("CANON_TRIAL_KEYS")
	load := func(path string) solana.PrivateKey {
		k, err := solana.PrivateKeyFromSolanaKeygenFile(path)
		require(t, err)
		return k
	}
	builder := load(os.Getenv("SOLANA_KEYPAIR_PATH"))
	buyer := load(filepath.Join(dir, "canon-devnet-01a28952", "buyer.json"))
	if builder.PublicKey() != market.Builder || buyer.PublicKey().String() != "2KiGq47z3erbVyojKm8xFTDAtmA2EDNXFCUFbyskdSvq" {
		t.Fatal("wrong trial wallets")
	}
	if step == "fund" {
		artist := load(filepath.Join(dir, "canon-seed-01", "artist.json"))
		if artist.PublicKey() != market.Artist {
			t.Fatal("wrong artist")
		}
		var ix []solana.Instruction
		for _, target := range []struct {
			k   solana.PublicKey
			min uint64
		}{{artist.PublicKey(), 2_000_000}, {buyer.PublicKey(), 22_000_000}} {
			bal, err := s.RPC.GetBalance(ctx, target.k, rpc.CommitmentConfirmed)
			require(t, err)
			if bal.Value < target.min {
				ix = append(ix, system.NewTransferInstruction(target.min-bal.Value, builder.PublicKey(), target.k).Build())
			}
		}
		if len(ix) == 0 {
			return
		}
		h, err := s.RPC.GetLatestBlockhash(ctx, rpc.CommitmentConfirmed)
		require(t, err)
		tx, err := solana.NewTransaction(ix, h.Value.Blockhash, solana.TransactionPayer(builder.PublicKey()))
		require(t, err)
		executeTrial(t, ctx, s, builder, tx)
		return
	}
	venue := os.Getenv("CANON_VENUE")
	migration, artistDir := "", "canon-seed-01"
	if venue == "damm" {
		market, migration, artistDir = migrated.Market, migrated.Migration, "canon-devnet-01a28952"
	} else if venue != "dbc" {
		t.Fatal("choose dbc or damm")
	}
	key := buyer
	var result launch.Prepared
	switch step {
	case "builder", "artist", "empty", "wrong":
		key = builder
		role := "builder"
		if step == "artist" {
			key = load(filepath.Join(dir, artistDir, "artist.json"))
			role = "artist"
		}
		if step == "wrong" {
			key = buyer
		}
		c := launch.Claim{Wallet: key.PublicKey(), Mint: market.Mint, Role: role, Source: venue, Migration: migration}
		if step == "wrong" || step == "empty" {
			var failure struct{ Error string }
			post("fees/claim", c, 422, &failure)
			want := "wallet does not match role"
			if step == "empty" {
				want = "no fees available"
				if venue == "damm" {
					want = "no fees or output available"
				}
			}
			if failure.Error != want {
				t.Fatalf("expected %q, got %q", want, failure.Error)
			}
			return
		}
		post("fees/claim", c, 200, &result)
	case "buy", "sell", "exactOut", "partialFill", "preview", "sellOut":
		o := launch.Order{Mint: market.Mint, Wallet: key.PublicKey(), Side: "buy", Mode: "exactIn", Amount: "10000000", Migration: migration}
		if step == "sell" {
			o.Side = "sell"
			o.Amount = "2000000000"
		}
		if step == "exactOut" {
			o.Mode = "exactOut"
			o.Amount = "100000000"
			if venue == "damm" {
				o.Budget = "2000000"
			}
		}
		if step == "sellOut" {
			o.Side = "sell"
			o.Mode = "exactOut"
			o.Amount = "100000"
			if venue == "damm" {
				o.Budget = "1000000000"
			}
		}
		if step == "preview" {
			o.Amount = "1000000"
		}
		if step == "partialFill" {
			o.Mode = step
			o.Amount = "1000000"
		}
		var response struct {
			QuoteID string
			Quote   launch.Preview
		}
		post("quote", o, 200, &response)
		t.Logf("preview %+v", response.Quote)
		build := map[string]any{"wallet": o.Wallet, "quoteId": response.QuoteID}
		if step == "preview" {
			post("sell", build, 409, nil)
			post("buy", map[string]any{"wallet": builder.PublicKey(), "quoteId": response.QuoteID}, 409, nil)
			time.Sleep(11 * time.Second)
			post("buy", build, 409, nil)
			return
		}
		post(o.Side, build, 200, &result)
		if !reflect.DeepEqual(result.Quote, response.Quote) || result.Quote.Side != o.Side {
			t.Fatal("quote changed")
		}
	default:
		t.Fatal("invalid step")
	}
	if result.Quote.Venue != venue || result.Quote.Mint != market.Mint || result.Quote.Wallet != key.PublicKey() {
		t.Fatal("wrong routing")
	}
	tx, err := solana.TransactionFromBase64(result.Transaction)
	require(t, err)
	t.Log(fmt.Sprintf("%s %s", venue, step))
	receipt := executeTrial(t, ctx, s, key, tx)
	reconcile(t, result.Quote, tx, receipt)
}
