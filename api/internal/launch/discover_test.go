package launch

import (
	"bytes"
	"os"
	"slices"
	"testing"
	"time"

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
		if p.Symbol == "" || p.Mint.IsZero() || seen[p.Mint] || p.DefaultTarget() != 1_000*pow10(p.Decimals) {
			t.Fatal("bad parent", p)
		}
		seen[p.Mint] = true
		last := uint64(0)
		for _, c := range p.Curves {
			if c.Config.IsZero() || seen[c.Config] || c.Target <= last || c.Target%pow10(p.Decimals) != 0 || !SiteCurve(p.Mint, c.Target) {
				t.Fatal("bad curve", p.Symbol, c)
			}
			seen[c.Config], last = true, c.Target
		}
	}
}

func TestDiscoverPause(t *testing.T) {
	for _, first := range []bool{true, false} {
		var total time.Duration
		for i := range listedCurves {
			total += discoverPause(i, first)
		}
		if total > 30*time.Second {
			t.Fatal("a pass takes too long", first, total)
		}
	}
	for i, p := range listedParents {
		if listedCurves[i].config != p.Curves[0].Config || discoverPause(i, true) != 0 {
			t.Fatal("default curves are not read first")
		}
	}
}

func TestPoolMarket(t *testing.T) {
	p := listedParents[0]
	want := Market{Builder: solana.NewWallet().PublicKey(), Treasury: treasury, Config: p.Curves[0].Config, Mint: solana.NewWallet().PublicKey(), QuoteMint: p.Mint}
	pool, err := want.Pool()
	check(t, err)
	if got, ok := poolMarket(p.Mint, want.Config, pool, want.Builder, want.Mint); !ok || got != want {
		t.Fatal(got, ok)
	}
	if _, ok := poolMarket(p.Mint, want.Config, solana.NewWallet().PublicKey(), want.Builder, want.Mint); ok {
		t.Fatal("accepted a pool at the wrong address")
	}
}

func TestMarketsMergeAndHide(t *testing.T) {
	p := listedParents[3]
	found := Market{Builder: solana.NewWallet().PublicKey(), Treasury: treasury, Config: p.Curves[0].Config, Mint: solana.NewWallet().PublicKey(), QuoteMint: p.Mint}
	saved := found
	saved.Mint = solana.NewWallet().PublicKey()
	s := &Service{}
	s.discovered.pools = map[solana.PublicKey][]Market{p.Curves[0].Config: {found}}
	s.remember(saved)
	s.remember(found) // Already known, so it must not appear twice.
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
		for _, curve := range p.Curves {
			c, err := s.Config(ctx, Market{Builder: solana.NewWallet().PublicKey(), Treasury: treasury, Config: curve.Config, Mint: solana.NewWallet().PublicKey(), QuoteMint: p.Mint})
			check(t, err)
			if c.MigrationQuoteThreshold != curve.Target {
				t.Fatal(p.Symbol, c.MigrationQuoteThreshold)
			}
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
