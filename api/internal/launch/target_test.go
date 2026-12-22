package launch

import (
	"testing"
)

func TestGraduationQuotes(t *testing.T) {
	for _, p := range listedParents {
		mint, name := p.Mint, p.Symbol
		n, e := Market{QuoteMint: mint}.graduationTarget()
		if e != nil || n != 1_000_000_000 {
			t.Fatal(name, n, e)
		}
		_, err := Market{QuoteMint: mint}.curve(n)
		check(t, err)
	}
	n, e := Market{}.graduationTarget()
	if e != nil || n != threshold {
		t.Fatal("native SOL target", n, e)
	}
}

func TestParentTargetCurve(t *testing.T) {
	for _, p := range listedParents {
		mint, name := p.Mint, p.Symbol
		t.Run(name, func(t *testing.T) {
			m := Market{QuoteMint: mint}
			for _, n := range []uint64{1_000_000_000, 5_000_000_000, 10_000_000_000} {
				p, e := m.curve(n)
				check(t, e)
				if p.MigrationQuoteThreshold != n || p.CreatorPermanentLockedLiquidityPercentage != 80 || p.PartnerPermanentLockedLiquidityPercentage != 20 {
					t.Fatal("wrong curve")
				}
			}
		})
	}
}
