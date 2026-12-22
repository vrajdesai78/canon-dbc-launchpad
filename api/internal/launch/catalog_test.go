package launch

import "testing"

func TestCatalog(t *testing.T) {
	rows, err := Catalog()
	check(t, err)
	if len(rows) != 12 || rows[0].Mint.String() != "A6rFcxMCcyXELAqiP6XAVwszaUMzEJdAu4vaT4VmjVje" || rows[4].QuoteMint != rows[0].Mint {
		t.Fatal("catalog lost the recorded Devnet markets")
	}
}
