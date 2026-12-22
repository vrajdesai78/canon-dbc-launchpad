package launch

import "errors"

// graduationTarget keeps native SOL curves on the 0.1 SOL preset. Pairs start
// from their default curve.
func (m Market) graduationTarget() (uint64, error) {
	if m.QuoteMint.IsZero() {
		return threshold, nil
	}
	p, ok := parentOf(m.QuoteMint)
	if !ok {
		return 0, errors.New("unsupported parent")
	}
	return p.DefaultTarget(), nil
}
