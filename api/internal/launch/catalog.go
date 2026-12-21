package launch

import (
	"encoding/json"
	"errors"

	_ "embed"
)

//go:embed catalog.json
var catalogJSON []byte

// Catalog lists the Devnet markets this process can inspect. The file holds public keys only.
func Catalog() ([]Market, error) {
	var rows []Market
	if err := json.Unmarshal(catalogJSON, &rows); err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, errors.New("catalog is empty")
	}
	for _, m := range rows {
		if err := m.validate(); err != nil {
			return nil, err
		}
	}
	return rows, nil
}
