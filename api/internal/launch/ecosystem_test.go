package launch

import (
	"encoding/json"
	"github.com/gagliardetto/solana-go"
	"math/big"
	"testing"
)

func TestParentPreset(t *testing.T) {
	rows, e := Catalog()
	check(t, e)
	m := rows[3]
	check(t, m.validate())
	c, e := m.curve(1000000000)
	check(t, e)
	if c.MigrationQuoteThreshold != 1000000000 || c.CreatorTradingFeePercentage != 80 || c.CollectFeeMode != 0 || c.PartnerPermanentLockedLiquidityPercentage != 20 {
		t.Fatal("wrong parent economics")
	}
	pool, e := m.Pool()
	check(t, e)
	if pool.String() != "HEtFxJuGrtoyaf4LpHgAxL2TmkLZJWWrG5VDH137oCPn" {
		t.Fatal(pool)
	}
	for _, bad := range []solana.PublicKey{m.Mint, solana.WrappedSol, m.Builder} {
		other := m
		other.QuoteMint = bad
		if other.validate() == nil {
			t.Fatal("accepted quote")
		}
	}
	m.Artist = rows[0].Artist
	if m.validate() == nil {
		t.Fatal("substituted treasury")
	}
	if expectedLock(big.NewInt(101), 0).Int64() != 81 || expectedLock(big.NewInt(101), 1).Int64() != 20 {
		t.Fatal("incorrect residual")
	}
	b, e := json.Marshal(Preview{QuoteMint: tide, LP: 42, Protocol: 2})
	check(t, e)
	var v map[string]any
	check(t, json.Unmarshal(b, &v))
	if v["distributableFeeUnits"] != "42" || v["protocolFeeUnits"] != "2" || v["protocolFeeLamports"] != nil {
		t.Fatal(string(b))
	}
}

func TestExistingParentMarkets(t *testing.T) {
	rows, err := Catalog()
	check(t, err)
	seen := map[string]bool{}
	for _, m := range rows {
		if m.QuoteMint.IsZero() {
			continue
		}
		name := m.ParentSymbol()
		if name == "" || seen[name] || m.Artist != treasury {
			t.Fatal("unexpected or duplicate seed pair", name)
		}
		seen[name] = true
		c, e := m.curve(1000000000)
		check(t, e)
		if c.MigrationQuoteThreshold != 1_000_000_000 || c.CreatorTradingFeePercentage != 80 || c.PartnerPermanentLockedLiquidityPercentage != 20 {
			t.Fatal("wrong child preset", name)
		}
		b, e := json.Marshal(Preview{QuoteMint: m.QuoteMint, LP: 10})
		check(t, e)
		var jsonValue map[string]any
		check(t, json.Unmarshal(b, &jsonValue))
		if jsonValue["distributableFeeUnits"] != "10" || jsonValue["distributableFeeLamports"] != nil {
			t.Fatal(name, "incorrect quote units")
		}
	}
	for _, name := range []string{"TIDE", "NOTES", "PROOF", "CANON"} {
		if !seen[name] {
			t.Fatal("missing parent", name)
		}
	}
}
