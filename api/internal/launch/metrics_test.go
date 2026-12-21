package launch

import (
	"math/big"
	"testing"
)

func TestQuoteScaleAndSupply(t *testing.T) {
	sqrt := new(big.Int).Lsh(big.NewInt(1), 63)
	for _, item := range []struct {
		scale           int64
		price, cap, fdv string
	}{{1000000, "0.2500000000000000", "5000.000000000000", "25000.000000000000"}, {1000000000, "0.0002500000000000", "5.000000000000", "25.000000000000"}} {
		v := stats(sqrt, item.scale, 100000000000, 20000000000, units(80000000000, 1000000), units(5000000, item.scale))
		if v.Price != item.price || v.Cap != item.cap || v.FDV != item.fdv || v.Float != "20000.000000" {
			t.Fatal(v)
		}
	}
}

func TestFillCap(t *testing.T) {
	price := big.NewRat(1, 10)
	for _, tc := range []struct {
		venue   string
		reserve int64
		want    string
	}{
		{"dbc", 90000000000, "1000.0000000000000000"}, {"dbc", 95000000000, "500.0000000000000000"}, {"damm", 95000000000, "10000.0000000000000000"}, {"dbc", 100000000001, ""},
	} {
		if got := fillCap(price, tc.venue, big.NewInt(tc.reserve)); got != tc.want {
			t.Fatal(got)
		}
	}
}
