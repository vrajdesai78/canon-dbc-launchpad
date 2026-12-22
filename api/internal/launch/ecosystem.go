package launch

import (
	"context"
	"encoding/json"
	"errors"
	"os"
)

// ListParent admits a confirmed parent pair without the legacy artist approval.
// The creator signed pool creation. No client-provided fee or display data is trusted.
func (s *Service) ListParent(ctx context.Context, m Market) error {
	if s.Studio == nil || !CurrentParent(m.QuoteMint) {
		return Invalid("only listed parents appear on the home page, open this token by its link")
	}
	v, e := s.Inspect(ctx, m)
	if e != nil {
		return e
	}
	rows, e := Catalog()
	if e != nil {
		return e
	}
	for _, x := range rows {
		if x.Mint == m.Mint {
			return nil
		}
	}
	if p, _ := parentOf(m.QuoteMint); !p.Accepts(v.Config.MigrationQuoteThreshold) {
		return Invalid("unsupported graduation target")
	}
	if !symbolPatternParent(v.Symbol) || v.Name == "" {
		return Invalid("invalid token")
	}
	st := s.Studio
	st.mu.Lock()
	defer st.mu.Unlock()
	for _, x := range st.parents {
		if x.Mint == m.Mint {
			return nil
		}
	}
	next := append(st.parents, m)
	data, e := json.Marshal(next)
	if e != nil {
		return e
	}
	name := st.file + ".parents"
	if e = os.WriteFile(name+".tmp", data, 0600); e != nil {
		return e
	}
	if e = os.Rename(name+".tmp", name); e != nil {
		return e
	}
	st.parents = next
	return nil
}

func symbolPatternParent(s string) bool {
	if len(s) < 1 || len(s) > 10 {
		return false
	}
	for _, r := range s {
		if !(r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}
func (s *Studio) loadParents() error {
	data, e := os.ReadFile(s.file + ".parents")
	if errors.Is(e, os.ErrNotExist) {
		return nil
	}
	if e != nil {
		return e
	}
	if e = json.Unmarshal(data, &s.parents); e != nil {
		return e
	}
	for _, m := range s.parents {
		if m.validate() != nil || !CurrentParent(m.QuoteMint) {
			return errors.New("invalid parent market")
		}
	}
	return nil
}
