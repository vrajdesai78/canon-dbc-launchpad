package launch

import (
	_ "embed"
	"encoding/json"

	"github.com/gagliardetto/solana-go"
)

// Parent is a quote token the site lists. Every new launch against it reuses
// one immutable config, so a single query finds all of its markets.
type Parent struct {
	Symbol string           `json:"symbol"`
	Mint   solana.PublicKey `json:"mint"`
	Config solana.PublicKey `json:"config"`
	Target uint64           `json:"target,string"`
	Image  string           `json:"image"`
}

// web/lib/parents.json is an identical copy for the browser's own checks.
//
//go:embed parents.json
var parentsJSON []byte

var listedParents = func() []Parent {
	var rows []Parent
	if err := json.Unmarshal(parentsJSON, &rows); err != nil {
		panic(err)
	}
	return rows
}()

// parents names every six-decimal quote mint Canon has used, including retired ones.
var parents = func() map[solana.PublicKey]string {
	names := map[solana.PublicKey]string{
		tide: "TIDE",
		solana.MustPublicKeyFromBase58("4R5fUdm2hiVJWEtdDBaeUDoC28bbqRHQFcrbkGBEkDNE"): "NOTES",
		solana.MustPublicKeyFromBase58("5qRrmr76HHngg825tMyz5XJbGntKoZDQT2LCTeHRfDbD"): "PROOF",
		solana.MustPublicKeyFromBase58("AUp3umzCoMauG7PxM6WpATobCBzvFH3aaj2T9SD8zHz5"): "CANON",
	}
	for _, p := range listedParents {
		names[p.Mint] = p.Symbol
	}
	return names
}()

// ListedParent returns the site's entry for a quote mint.
func ListedParent(mint solana.PublicKey) (Parent, bool) {
	for _, p := range listedParents {
		if p.Mint == mint {
			return p, true
		}
	}
	return Parent{}, false
}

// CurrentParent reports whether the site lists markets priced in this mint.
func CurrentParent(mint solana.PublicKey) bool {
	_, ok := ListedParent(mint)
	return ok
}
