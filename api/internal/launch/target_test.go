package launch

import (
	"testing"
)

func TestGraduationQuotes(t *testing.T) {
	s := &Service{}
	for mint, name := range parents {
		n, e := s.graduationTarget(t.Context(), Market{QuoteMint: mint})
		if e != nil || n != parentGraduationUnits {
			t.Fatal(name, n, e)
		}
		_, err := Market{QuoteMint: mint}.curve(n)
		check(t, err)
	}
	n, e := s.graduationTarget(t.Context(), Market{})
	if e != nil || n != threshold {
		t.Fatal("native SOL target", n, e)
	}
}

func TestParentTargetCurve(t *testing.T) {
	if graduationLamports != 100_000_000 || parentGraduationUnits != 1_000_000_000 {
		t.Fatal("wrong graduation target")
	}
	for mint, name := range parents {
		t.Run(name, func(t *testing.T) {
			m := Market{QuoteMint: mint}
			for _, n := range []uint64{2_780_418_806, 3_019_255_364, 2_897_191_446} {
				p, e := m.curve(n)
				check(t, e)
				if p.MigrationQuoteThreshold != n || p.CreatorPermanentLockedLiquidityPercentage != 80 || p.PartnerPermanentLockedLiquidityPercentage != 20 {
					t.Fatal("wrong curve")
				}
			}
		})
	}
}
