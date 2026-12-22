package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/vrajdesai78/canon/api/internal/launch"
)

func TestReserveOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pool")
	if err := reserve(path, "first"); err != nil {
		t.Fatal(err)
	}
	if err := reserve(path, "second"); !os.IsExist(err) {
		t.Fatal(err)
	}
	b, e := os.ReadFile(path)
	if e != nil || string(b) != "first" {
		t.Fatal("receipt changed")
	}
}

func TestSelection(t *testing.T) {
	m := launch.Market{Mint: solana.NewWallet().PublicKey(), QuoteMint: solana.MustPublicKeyFromBase58("A6rFcxMCcyXELAqiP6XAVwszaUMzEJdAu4vaT4VmjVje")}
	key := solana.NewWallet().PrivateKey
	const standard, older = 1_000_000_000, 12_239_508_058
	for name, tc := range map[string]struct {
		k      keeper
		target uint64
		want   bool
	}{
		"read-only":         {keeper{auto: true}, standard, false},
		"auto standard":     {keeper{auto: true, payer: key}, standard, true},
		"auto other target": {keeper{auto: true, payer: key}, older, false},
		"auto tiny target":  {keeper{auto: true, payer: key}, 1, false},
		"named":             {keeper{payer: key, approved: map[solana.PublicKey]bool{m.Mint: true}}, older, true},
		"not named":         {keeper{payer: key, approved: map[solana.PublicKey]bool{}}, standard, false},
	} {
		if got := tc.k.selected(m, tc.target); got != tc.want {
			t.Errorf("%s: selected %t", name, got)
		}
	}
}

func TestAutoSkipsUnlistedParents(t *testing.T) {
	k := keeper{auto: true, payer: solana.NewWallet().PrivateKey}
	if k.selected(launch.Market{QuoteMint: solana.NewWallet().PublicKey()}, 1_000_000_000) {
		t.Fatal("would pay to migrate an unlisted parent")
	}
}

func TestSpendingLimit(t *testing.T) {
	k := keeper{budget: 100}
	if !k.afford(60) || k.afford(41) || !k.afford(40) || k.afford(1) || k.afford(^uint64(0)) || k.spent != 100 {
		t.Fatal("limit not enforced", k.spent)
	}
}

func TestRetryOnlyAfterExpiry(t *testing.T) {
	seen := &rpc.SignatureStatusesResult{}
	failed := &rpc.SignatureStatusesResult{Err: "error"}
	for _, tc := range []struct {
		status    *rpc.SignatureStatusesResult
		now, last uint64
		retry     bool
	}{{nil, 10, 10, false}, {nil, 11, 10, true}, {seen, 11, 10, false}, {failed, 11, 10, false}} {
		if retry, _ := outcome(tc.status, tc.now, tc.last); retry != tc.retry {
			t.Errorf("%+v retried %t", tc, retry)
		}
	}
	for _, bad := range []string{"", "x 1", solana.Signature{1}.String(), solana.Signature{1}.String() + " 0"} {
		if _, _, e := parseReceipt(bad); e == nil {
			t.Errorf("accepted receipt %q", bad)
		}
	}
	if sig, h, e := parseReceipt(solana.Signature{1}.String() + " 42"); e != nil || h != 42 || sig != (solana.Signature{1}) {
		t.Fatal("receipt did not round trip")
	}
}

func TestLoadPayer(t *testing.T) {
	key := solana.NewWallet().PrivateKey
	wide := make([]int, len(key))
	for i, b := range key {
		wide[i] = int(b)
	}
	text, _ := json.Marshal(wide)
	path := filepath.Join(t.TempDir(), "payer")
	if e := os.WriteFile(path, text, 0600); e != nil {
		t.Fatal(e)
	}
	for _, value := range []string{string(text), path} {
		if got, e := loadPayer(value); e != nil || got.PublicKey() != key.PublicKey() {
			t.Fatal("keypair rejected")
		}
	}
	wide[40] ^= 1
	text, _ = json.Marshal(wide)
	for _, value := range []string{"", "[1,2]", string(text)} {
		if _, e := loadPayer(value); e == nil {
			t.Fatal("bad keypair accepted")
		}
	}
}

func TestRemoteMarkets(t *testing.T) {
	want := launch.Market{Builder: solana.NewWallet().PublicKey(), Treasury: solana.NewWallet().PublicKey(), Config: solana.NewWallet().PublicKey(), Mint: solana.NewWallet().PublicKey(), QuoteMint: solana.NewWallet().PublicKey()}
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/projects" {
			w.WriteHeader(404)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"network": "devnet", "projects": []launch.Market{want}})
	}))
	defer api.Close()
	rows, e := markets(context.Background(), nil, api.URL+"/")
	if e != nil || len(rows) != 1 || rows[0] != want {
		t.Fatal(rows, e)
	}
	if _, e = markets(context.Background(), nil, api.URL+"/missing"); e == nil {
		t.Fatal("accepted an error page")
	}
}

func keyJSON(key solana.PrivateKey) string {
	wide := make([]int, len(key))
	for i, b := range key {
		wide[i] = int(b)
	}
	text, _ := json.Marshal(wide)
	return string(text)
}
