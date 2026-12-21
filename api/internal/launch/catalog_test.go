package launch

import "testing"

func TestCatalog(t *testing.T) {
	rows, err := Catalog()
	check(t, err)
	if len(rows) < 4 || rows[2].Mint.String() != "AUp3umzCoMauG7PxM6WpATobCBzvFH3aaj2T9SD8zHz5" {
		t.Fatal("catalog lost the recorded Devnet markets")
	}
}
