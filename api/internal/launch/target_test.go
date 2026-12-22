package launch

import (
	"os"
	"testing"
	"time"
)

func TestGraduationQuotes(t *testing.T) {
	if os.Getenv("CHECK_GRADUATION") != "1" {
		t.Skip("read-only devnet")
	}
	s, e := Open(t.Context(), "https://api.devnet.solana.com")
	check(t, e)
	defer s.Close()
	for mint, name := range parents {
		n, e := s.graduationTarget(t.Context(), Market{QuoteMint: mint})
		t.Log(name, n, e)
		if e != nil && e != ErrTargetUnavailable {
			t.Error(e)
		}
		if e == ErrTargetUnavailable && n != 0 {
			t.Fatal("unexpected fallback")
		}
		if e == nil {
			_, err := Market{}.curve(n)
			check(t, err)
		}
		time.Sleep(time.Second)
	}
}

func TestParentTargetCurve(t *testing.T) {
	if graduationLamports != 100_000_000 {
		t.Fatal("wrong SOL target")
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
