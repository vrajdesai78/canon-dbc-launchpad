package launch

import (
	"encoding/binary"
	"encoding/json"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

// TestReefReceipts reconciles archived signatures without any signing wallet.
func TestReefReceipts(t *testing.T) {
	var audit struct {
		Market   Market
		Receipts map[string]struct {
			Signature                      solana.Signature
			Slot                           uint64
			Reef, Tide, Burn, LP, Protocol int64
		}
	}
	raw, e := os.ReadFile("../../testdata/reef-receipts.json")
	check(t, e)
	check(t, json.Unmarshal(raw, &audit))
	m := audit.Market
	check(t, m.validate())
	rows := audit.Receipts
	if len(rows) != 14 || m.QuoteMint != tide {
		t.Fatal("incomplete audit")
	}
	for source, orders := range map[string][]string{"dbc": {"buy", "sell", "fill"}, "damm": {"post-buy", "post-sell"}} {
		var lp, protocol int64
		for _, id := range orders {
			lp += rows[id].LP
			protocol += rows[id].Protocol
		}
		creator, partner := rows[source+"-builder"], rows[source+"-treasury"]
		gross := partner.Tide + partner.Burn
		if partner.Burn != gross/2 || partner.Burn == 0 || creator.Tide <= 0 {
			t.Fatal("wrong burn or creator share")
		}
		if source == "dbc" {
			if lp != 8218385 || protocol != 2054595 || lp != creator.Tide+gross || creator.Tide != 6574707 {
				t.Fatal("curve split")
			}
		} else if lp != 109620 || protocol != 27404 || lp-creator.Tide-gross != 2 || creator.Tide != 87695 {
			t.Fatal("DAMM split")
		}
	}
	if rows["dbc-treasury"].Burn+rows["damm-treasury"].Burn != 832800 {
		t.Fatal("burn total")
	}
	url := os.Getenv("CANON_VERIFY_RPC")
	if url == "" {
		t.Log("offline receipt arithmetic only")
		return
	}
	ctx := t.Context()
	s, e := Open(ctx, url)
	check(t, e)
	defer s.Close()
	proof, e := s.VerifyLocks(ctx, m, rows["migration"].Signature)
	check(t, e)
	t.Log("permanently locked", proof.Pool, proof.Total)
	for id, row := range rows {
		time.Sleep(2100 * time.Millisecond)
		r, e := s.RPC.GetTransaction(ctx, row.Signature, &rpc.GetTransactionOpts{Encoding: solana.EncodingBase64, Commitment: rpc.CommitmentFinalized})
		check(t, e)
		if r.Slot != row.Slot || r.Meta == nil || r.Meta.Err != nil {
			t.Fatal(id, "receipt mismatch")
		}
		tx, e := r.Transaction.GetTransaction()
		check(t, e)
		keys := tx.Message.AccountKeys
		if tx.Signatures[0] != row.Signature {
			t.Fatal("wrong transaction")
		}
		if row.Tide == 0 {
			continue
		}
		balance := func(tokens []rpc.TokenBalance, k solana.PublicKey) int64 {
			var sum int64
			for _, b := range tokens {
				if b.Owner != nil && *b.Owner == keys[0] && b.Mint == k {
					v, e := strconv.ParseInt(b.UiTokenAmount.Amount, 10, 64)
					check(t, e)
					sum += v
				}
			}
			return sum
		}
		for mint, want := range map[solana.PublicKey]int64{m.Mint: row.Reef, tide: row.Tide} {
			if balance(r.Meta.PostTokenBalances, mint)-balance(r.Meta.PreTokenBalances, mint) != want {
				t.Fatal(id, "wallet delta mismatch")
			}
		}
		var burned int64
		for _, ix := range tx.Message.Instructions {
			if keys[ix.ProgramIDIndex] == solana.TokenProgramID && len(ix.Data) == 10 && ix.Data[0] == 15 {
				if keys[0] != treasury || keys[ix.Accounts[1]] != tide || ix.Data[9] != 6 {
					t.Fatal("unexpected burn")
				}
				burned += int64(binary.LittleEndian.Uint64(ix.Data[1:9]))
			}
		}
		if burned != row.Burn {
			t.Fatal(id, "burn mismatch")
		}
	}
}
