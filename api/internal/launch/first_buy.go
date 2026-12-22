package launch

import (
	"context"

	"github.com/MeteoraAg/dbc-go/common"
	sdk "github.com/MeteoraAg/dbc-go/instructions"
	"github.com/gagliardetto/solana-go"
)

// FirstBuy reports the creator's purchase inside the launch transaction.
type FirstBuy struct {
	In  uint64 `json:"amountIn,string"`
	Out uint64 `json:"amountOut,string"`
}

// LaunchInstructions creates the pool. A non-zero spend, in raw quote units
// including the trading fee, also buys for the creator in the same transaction.
// Nobody can trade in between, so the quoted output is the exact minimum.
func (s *Service) LaunchInstructions(ctx context.Context, m Market, name, symbol, uri string, spend uint64) ([]solana.Instruction, *FirstBuy, error) {
	ix, err := s.PoolInstructions(ctx, m, name, symbol, uri)
	if err != nil || spend == 0 {
		return ix, nil, err
	}
	c, err := s.Config(ctx, m)
	if err != nil {
		return nil, nil, err
	}
	q, err := s.DBC.SwapQuote(sdk.SwapQuoteParams{
		Pool:      &common.Pool{Config: m.Config, Creator: m.Builder, BaseMint: m.Mint, BaseReserve: supply, SqrtPrice: c.SqrtStartPrice},
		Config:    c,
		Direction: sdk.Buy, Mode: sdk.ExactIn, Amount: spend, BundledInitialization: true,
	})
	if err != nil || q.AmountOut == 0 || q.AmountIn != spend {
		return nil, nil, Invalid("first buy is too small or fills the whole curve")
	}
	// The launch itself must not complete the curve.
	if q.AmountIn-q.TradingFee-q.ProtocolFee >= c.MigrationQuoteThreshold {
		return nil, nil, Invalid("first buy is too small or fills the whole curve")
	}
	buy, err := s.DBC.Swap(ctx, sdk.SwapParams{
		Config: m.Config, BaseMint: m.Mint, QuoteMint: m.quote(), Payer: m.Builder,
		Direction: sdk.Buy, Mode: sdk.ExactIn, AmountIn: spend, MinOut: q.AmountOut, BundledInitialization: true,
	})
	if err != nil {
		return nil, nil, err
	}
	return append(ix, buy...), &FirstBuy{In: spend, Out: q.AmountOut}, nil
}
