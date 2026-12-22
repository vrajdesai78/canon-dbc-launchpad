package launch

import (
	"context"
	"errors"
	"github.com/gagliardetto/solana-go"
)

const (
	// parentGraduationUnits is 1,000 six-decimal quote tokens.
	parentGraduationUnits = 1_000_000_000
)

// GraduationTarget returns the parent-token amount required to graduate a new child market.
func (s *Service) GraduationTarget(ctx context.Context, quote solana.PublicKey) (uint64, error) {
	return s.graduationTarget(ctx, Market{QuoteMint: quote})
}

// graduationTarget keeps native SOL curves on the 0.1 SOL preset. Parent pairs
// use a fixed amount so the browser can verify the config.
func (s *Service) graduationTarget(_ context.Context, m Market) (uint64, error) {
	if m.QuoteMint.IsZero() {
		return threshold, nil
	}
	p, ok := parentOf(m.QuoteMint)
	if !ok {
		return 0, errors.New("unsupported parent")
	}
	return p.DefaultTarget(), nil
}
