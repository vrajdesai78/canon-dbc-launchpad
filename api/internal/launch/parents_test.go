package launch

import (
	"testing"

	"github.com/gagliardetto/solana-go"
)

func TestParentTargets(t *testing.T) {
	listed := Parent{Decimals: 6, Curves: []Curve{{Target: 1_000_000_000}, {Target: 5_000_000_000}}}
	if listed.DefaultTarget() != 1_000_000_000 || !listed.Accepts(5_000_000_000) || listed.Accepts(10_000_000_000) {
		t.Fatal("a listed parent accepts only its own curves")
	}
	for _, d := range []uint8{5, 6, 9} {
		p := Parent{Decimals: d}
		if p.DefaultTarget() != 1_000*pow10(d) || !p.Accepts(p.DefaultTarget()) || !p.Accepts(1_000_000*pow10(d)) {
			t.Fatal("standard targets", d)
		}
		for _, bad := range []uint64{0, 1, 1_000*pow10(d) + 1, 2_000 * pow10(d)} {
			if p.Accepts(bad) {
				t.Fatal("accepted", bad, d)
			}
		}
	}
}

func TestSafeSymbol(t *testing.T) {
	mint := solana.NewWallet().PublicKey()
	for raw, want := range map[string]string{
		"WIF\x00\x00": "WIF", "met": shortMint(mint), "SOL": shortMint(mint),
		"": shortMint(mint), "two words": shortMint(mint), "<b>": shortMint(mint), "TOOLONGTICKER": shortMint(mint),
	} {
		if got := safeSymbol(raw, mint); got != want {
			t.Errorf("%q became %q", raw, got)
		}
	}
}

// Unknown quote tokens never pass as a parent until LearnParent accepts them.
func TestUnlearnedParent(t *testing.T) {
	m := Market{Builder: solana.NewWallet().PublicKey(), Treasury: treasury, Config: solana.NewWallet().PublicKey(), Mint: solana.NewWallet().PublicKey(), QuoteMint: solana.NewWallet().PublicKey()}
	if m.validate() == nil {
		t.Fatal("accepted an unchecked parent")
	}
	learned.Store(m.QuoteMint, Parent{Symbol: "WIF", Mint: m.QuoteMint, Decimals: 9})
	t.Cleanup(func() { learned.Delete(m.QuoteMint) })
	check(t, m.validate())
	if m.quoteScale() != 1_000_000_000 || CurrentParent(m.QuoteMint) {
		t.Fatal("wrong units or listing")
	}
	s := &Service{}
	s.discovered.pools = map[solana.PublicKey][]Market{listedParents[0].Curves[0].Config: {m}}
	if s.Listed(m.Mint) {
		t.Fatal("listed an unlisted parent")
	}
}
