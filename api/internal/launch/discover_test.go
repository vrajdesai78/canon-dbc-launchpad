package launch

import (
	"bytes"
	"os"
	"slices"
	"testing"

	"github.com/gagliardetto/solana-go"
)

func TestParentFilesMatch(t *testing.T) {
	web, err := os.ReadFile("../../../web/lib/parents.json")
	if os.IsNotExist(err) {
		t.Skip("API built without the web folder")
	}
	check(t, err)
	if !bytes.Equal(web, parentsJSON) {
		t.Fatal("web/lib/parents.json and api/internal/launch/parents.json differ")
	}
	seen := map[solana.PublicKey]bool{}
	for _, p := range listedParents {
		if p.Symbol == "" || p.Mint.IsZero() || p.Config.IsZero() || seen[p.Mint] || seen[p.Config] || !StandardTarget(p.Target) {
			t.Fatal("bad parent", p)
		}
		seen[p.Mint], seen[p.Config] = true, true
	}
}

func TestPoolMarket(t *testing.T) {
	p := listedParents[0]
	want := Market{Builder: solana.NewWallet().PublicKey(), Artist: treasury, Config: p.Config, Mint: solana.NewWallet().PublicKey(), QuoteMint: p.Mint}
	pool, err := want.Pool()
	check(t, err)
	data := append(want.Builder.Bytes(), want.Mint.Bytes()...)
	if got, ok := poolMarket(p, pool, data); !ok || got != want {
		t.Fatal(got, ok)
	}
	if _, ok := poolMarket(p, solana.NewWallet().PublicKey(), data); ok {
		t.Fatal("accepted a pool at the wrong address")
	}
	if _, ok := poolMarket(p, pool, data[:40]); ok {
		t.Fatal("accepted short data")
	}
}

func TestMarketsMergeAndHide(t *testing.T) {
	p := listedParents[3]
	found := Market{Builder: solana.NewWallet().PublicKey(), Artist: treasury, Config: p.Config, Mint: solana.NewWallet().PublicKey(), QuoteMint: p.Mint}
	saved := found
	saved.Mint = solana.NewWallet().PublicKey()
	s := &Service{Studio: &Studio{parents: []Market{found, saved}}}
	s.discovered.pools = map[solana.PublicKey][]Market{p.Config: {found}}
	seeded, err := Catalog()
	check(t, err)
	rows, err := s.Markets()
	check(t, err)
	if len(rows) != len(seeded)+2 || rows[len(seeded)] != found || rows[len(seeded)+1] != saved {
		t.Fatal("wrong merge", len(rows))
	}
	t.Setenv("CANON_HIDDEN_MINTS", " "+found.Mint.String()+", ,")
	rows, err = s.Markets()
	check(t, err)
	if slices.Contains(rows, found) || !slices.Contains(rows, saved) {
		t.Fatal("hidden mint still listed")
	}
}

// TestDiscoverMarkets reads Devnet only. BMAS was launched on the BONK config.
func TestDiscoverMarkets(t *testing.T) {
	ctx, s := verifyService(t)
	for _, p := range listedParents {
		c, err := s.Config(ctx, Market{Builder: solana.NewWallet().PublicKey(), Artist: treasury, Config: p.Config, Mint: solana.NewWallet().PublicKey(), QuoteMint: p.Mint})
		check(t, err)
		if c.MigrationQuoteThreshold != p.Target {
			t.Fatal(p.Symbol, c.MigrationQuoteThreshold)
		}
	}
	check(t, s.Refresh(ctx))
	rows, err := s.Markets()
	check(t, err)
	if !slices.ContainsFunc(rows, func(m Market) bool { return m.Mint.String() == "2KM1Fz1XiZgVUdSmR92XJ6nYSQepNb5HV29VFZm5bUm5" }) {
		t.Fatal("BMAS not found")
	}
	t.Log(len(rows), "markets")
}
