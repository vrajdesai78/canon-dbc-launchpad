package launch

import "testing"

func TestCatalog(t *testing.T) {
	rows, err := Catalog()
	check(t, err)
	if len(rows) != 12 || rows[0].Mint.String() != "A6rFcxMCcyXELAqiP6XAVwszaUMzEJdAu4vaT4VmjVje" || rows[4].QuoteMint != rows[0].Mint {
		t.Fatal("catalog lost the recorded Devnet markets")
	}
}

func TestMarketsOmitLegacyStudio(t *testing.T) {
	rows, err := Catalog()
	check(t, err)
	legacy := Market{Builder: rows[0].Builder, Artist: treasury, Config: rows[0].Config, Mint: tide}
	svc := &Service{Studio: &Studio{
		markets: []Market{legacy},
		parents: []Market{{Builder: rows[4].Builder, Artist: treasury, Config: rows[4].Config, Mint: rows[4].Mint, QuoteMint: tide}},
	}}
	listed, err := svc.Markets()
	check(t, err)
	if len(listed) != len(rows) {
		t.Fatal("legacy studio markets entered the public catalog", len(listed))
	}
	for _, m := range listed {
		if m.Mint == tide || m.QuoteMint == tide {
			t.Fatal("listed a retired market", m.Mint)
		}
	}
}
