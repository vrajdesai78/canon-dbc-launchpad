package launch

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/MeteoraAg/dbc-go/helpers"
	sdk "github.com/MeteoraAg/dbc-go/instructions"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

func verifyService(t *testing.T) (context.Context, *Service) {
	url := os.Getenv("CANON_VERIFY_RPC")
	if url == "" {
		t.Skip("set CANON_VERIFY_RPC for read-only verification")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	t.Cleanup(cancel)
	s, err := Open(ctx, url)
	check(t, err)
	t.Cleanup(s.Close)
	return ctx, s
}

// TestDiscoverMigration finds a known migration without being given its signature.
func TestDiscoverMigration(t *testing.T) {
	ctx, s := verifyService(t)
	rows, err := Catalog()
	check(t, err)
	sig, err := s.Migration(ctx, rows[0])
	check(t, err)
	if sig.String() != "5GaNvKjyCWj9deQGppc7X9tFaurjVQcUxKN48j4BxTYTAs8kCgvTkfT5TZNKxpfmxEhfHWy56JTepvasmRHEaWzH" {
		t.Fatal(sig)
	}
	proof, err := s.positions(ctx, rows[0], "")
	check(t, err)
	if proof.Migration != sig {
		t.Fatal(proof.Migration)
	}
}

// TestMigrationSimulation runs the BMAS migration unsigned and checks the
// resulting positions. Nothing is submitted.
func TestMigrationSimulation(t *testing.T) {
	ctx, s := verifyService(t)
	raw, err := os.ReadFile("../../testdata/bmas.json")
	check(t, err)
	var m Market
	check(t, json.Unmarshal(raw, &m))
	v, err := s.Inspect(ctx, m)
	check(t, err)
	if v.Pool.IsMigrated != 0 {
		t.Skip("already migrated")
	}
	if !StandardTarget(v.Config.MigrationQuoteThreshold) {
		t.Fatal("unexpected target")
	}
	pool, err := m.Pool()
	check(t, err)
	payer := solana.MustPublicKeyFromBase58("BiYtEZCSyZLHPj1eK2zrx5xd8AHfQoxwkQxz15ZRtMZQ")
	first, second := solana.NewWallet().PublicKey(), solana.NewWallet().PublicKey()
	ix, err := s.DBC.MigrateToDammV2(ctx, sdk.MigrateToDammV2Params{Pool: pool, Payer: payer, FirstPositionMint: first, SecondPositionMint: second})
	check(t, err)
	h, err := s.RPC.GetLatestBlockhash(ctx, rpc.CommitmentConfirmed)
	check(t, err)
	tx, err := solana.NewTransaction(ix, h.Value.Blockhash, solana.TransactionPayer(payer))
	check(t, err)
	dest, err := helpers.FindDammV2PoolPDA(solana.MustPublicKeyFromBase58(dammConfig), m.Mint, m.quote())
	check(t, err)
	accounts := migrationAccounts(tx, pool, m.Config, dest)
	if accounts == nil {
		t.Fatal("instruction not bound to market")
	}
	addresses := []solana.PublicKey{dest, accounts[7], accounts[6], accounts[10], accounts[9]}
	res, err := s.RPC.SimulateTransactionWithOpts(ctx, tx, &rpc.SimulateTransactionOpts{Commitment: rpc.CommitmentConfirmed, Accounts: &rpc.SimulateTransactionAccountsOpts{Encoding: solana.EncodingBase64, Addresses: addresses}})
	check(t, err)
	if res.Value.Err != nil || len(res.Value.Accounts) != 5 {
		t.Fatal(res.Value.Err, res.Value.Logs)
	}
	var data [5][]byte
	for i, a := range res.Value.Accounts {
		data[i] = a.Data.GetBinary()
	}
	t.Log("cost in lamports", res.Value.PreBalances[0]-res.Value.PostBalances[0])
	for i := range 2 {
		pos := data[1+2*i]
		t.Log("position", i, "unlocked", liquidity(pos[152:168]), "vested", liquidity(pos[168:184]), "permanent", liquidity(pos[184:200]))
	}
	proof, err := checkLocks(m, dest, first, second, addresses, data)
	check(t, err)
	t.Log("total", proof.Total, "creator", proof.Builder.Owner, "Canon", proof.Artist.Owner)
}
