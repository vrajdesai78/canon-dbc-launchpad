package launch

import (
	"context"
	"errors"
	"github.com/MeteoraAg/dbc-go/helpers"
	sdk "github.com/MeteoraAg/dbc-go/instructions"
	"github.com/gagliardetto/solana-go"
)

const (
	graduationLamports = 100_000_000
	// parentGraduationUnits is 1,000 six-decimal quote tokens.
	parentGraduationUnits = 1_000_000_000
)

// ErrTargetUnavailable prevents a fallback to stale or approximate pricing.
var ErrTargetUnavailable = errors.New("Could not quote a sale for 0.1 SOL. Check parent liquidity.")

// GraduationTarget returns the parent-token amount required to graduate a new child market.
func (s *Service) GraduationTarget(ctx context.Context, quote solana.PublicKey) (uint64, error) {
	return s.graduationTarget(ctx, Market{QuoteMint: quote})
}

// graduationTarget keeps native SOL curves on the 0.1 SOL preset. Parent pairs
// use a fixed 1,000 quote-token threshold so the browser can verify the config.
func (s *Service) graduationTarget(_ context.Context, m Market) (uint64, error) {
	if m.QuoteMint.IsZero() {
		return threshold, nil
	}
	if m.ParentSymbol() == "" {
		return 0, errors.New("unsupported parent")
	}
	return parentGraduationUnits, nil
}

// Use a funded Devnet holder only for unsigned simulation. No holder keys
// are needed and the simulated sale is never submitted or returned.
func (s *Service) simulateTarget(ctx context.Context, m Market, lamports uint64) (uint64, error) {
	pool, err := helpers.FindDammV2PoolPDA(solana.MustPublicKeyFromBase58(dammConfig), m.QuoteMint, solana.WrappedSol)
	if err != nil {
		return 0, err
	}
	holder := solana.MustPublicKeyFromBase58("BiYtEZCSyZLHPj1eK2zrx5xd8AHfQoxwkQxz15ZRtMZQ")
	q := Preview{Network: "devnet", Venue: "damm", Pool: pool, Wallet: holder, Mint: m.QuoteMint, QuoteMint: solana.WrappedSol, Side: "sell", Mode: "exactOut", Requested: lamports}
	ix, err := s.dammInstructions(ctx, q, nil, sdk.ExactOut, lamports, supply)
	if err != nil {
		return 0, err
	}
	sim, err := s.build(ctx, q, ix)
	if err != nil {
		if _, ok := err.(Invalid); ok {
			return 0, ErrTargetUnavailable
		}
		return 0, err
	}
	if sim.Quote.Out != lamports || sim.Quote.In == 0 || sim.Quote.In > supply {
		return 0, errors.New("invalid graduation quote")
	}
	return sim.Quote.In, nil
}
