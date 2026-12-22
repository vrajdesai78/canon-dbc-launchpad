package launch

import (
	"context"
	"regexp"
	"slices"

	"github.com/gagliardetto/solana-go"
)

var ticker = regexp.MustCompile("^[A-Z0-9]{1,10}$")

// List adds a confirmed launch to the public list at once, before the next
// scan finds it. Everything is read from the chain, never from the request.
func (s *Service) List(ctx context.Context, m Market) error {
	if !CurrentParent(m.QuoteMint) {
		return Invalid("only listed parents appear on the home page, open this token by its link")
	}
	v, err := s.Inspect(ctx, m)
	if err != nil {
		return err
	}
	if s.Listed(m.Mint) {
		return nil
	}
	if p, _ := parentOf(m.QuoteMint); !p.Accepts(v.Config.MigrationQuoteThreshold) {
		return Invalid("unsupported graduation target")
	}
	if !ticker.MatchString(v.Symbol) || v.Name == "" {
		return Invalid("invalid token")
	}
	s.remember(m)
	return nil
}

// remember keeps a verified market until the next complete scan replaces it.
func (s *Service) remember(m Market) {
	s.discovered.Lock()
	defer s.discovered.Unlock()
	if s.discovered.pools == nil {
		s.discovered.pools = map[solana.PublicKey][]Market{}
	}
	rows := s.discovered.pools[m.Config]
	if !slices.Contains(rows, m) {
		s.discovered.pools[m.Config] = append(slices.Clone(rows), m)
	}
}
