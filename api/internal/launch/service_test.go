package launch

import (
	dbc "github.com/MeteoraAg/dbc-go/generated"
	"github.com/gagliardetto/solana-go"
	"testing"
)

// TestPolicy rejects economically different configurations even if both recipients match.
func TestPolicy(t *testing.T) {
	p, err := preset()
	check(t, err)
	treasury := solana.NewWallet().PublicKey()
	c := dbc.PoolConfig{FeeClaimer: treasury, LeftoverReceiver: treasury, QuoteMint: solana.WrappedSol, TokenDecimal: 6, TokenUpdateAuthority: 1, FixedTokenSupplyFlag: 1, PreMigrationTokenSupply: supply, PostMigrationTokenSupply: supply, CreatorTradingFeePercentage: 80, CreatorPermanentLockedLiquidityPercentage: 80, PartnerPermanentLockedLiquidityPercentage: 20, MigrationOption: 1, MigrationQuoteThreshold: threshold, SqrtStartPrice: p.SqrtStartPrice, MigrationSqrtPrice: p.Curve[0].SqrtPrice}
	c.Curve[0] = dbc.LiquidityDistributionConfig(p.Curve[0])
	c.PoolFees.BaseFee.CliffFeeNumerator = 10000000
	check(t, checkConfig(&c, treasury))
	for name, change := range map[string]func(*dbc.PoolConfig){
		"hidden leftover":   func(v *dbc.PoolConfig) { v.LeftoverReceiver = solana.NewWallet().PublicKey() },
		"changed fee split": func(v *dbc.PoolConfig) { v.CreatorTradingFeePercentage = 99 },
		"unlocked liquidity": func(v *dbc.PoolConfig) {
			v.CreatorPermanentLockedLiquidityPercentage = 70
			v.CreatorLiquidityPercentage = 10
		},
		"additional curve range": func(v *dbc.PoolConfig) { v.Curve[1] = v.Curve[0] },
		"discount":               func(v *dbc.PoolConfig) { v.EnableFirstSwapWithMinFee = 1 },
		"transfer fee":           func(v *dbc.PoolConfig) { v.TransferFeeFlag = 1 },
		"migration deduction":    func(v *dbc.PoolConfig) { v.MigrationFeePercentage = 99 },
	} {
		t.Run(name, func(t *testing.T) {
			copy := c
			change(&copy)
			if checkConfig(&copy, treasury) == nil {
				t.Fatal("accepted modified policy")
			}
		})
	}
}
