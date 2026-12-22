// Package launch implements the Canon v1 Devnet market template.
package launch

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/MeteoraAg/dbc-go/common"
	dbc "github.com/MeteoraAg/dbc-go/generated"
	"github.com/MeteoraAg/dbc-go/helpers"
	sdk "github.com/MeteoraAg/dbc-go/instructions"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

const (
	devnet         = "EtWTRABZaYq6iMfeYKouRu166VU2xqa1wcaWoxPkrZBG"
	supply         = 100_000_000_000
	threshold      = 100_000_000
	builderPercent = 80
	artistPercent  = 100 - builderPercent
	feeNumerator   = 10_000_000
)

// Service shares confirmed RPC and SDK clients. It never holds signing keys.
type Service struct {
	history    receiptCache
	migrations migrationCache
	discovered discovery
	accounts   accountLoader
	finder     finder
	burned     burnLog
	Studio     *Studio
	RPC        *rpc.Client
	DBC        *sdk.DbcClient
}

// Reasons a service cannot start. Neither includes the RPC URL.
var (
	ErrWrongNetwork = errors.New("the RPC is not Solana Devnet")
	ErrNoRPC        = errors.New("the RPC did not answer in time")
)

// Open checks the genesis hash before allowing Devnet operations. It retries a
// busy or unreachable RPC until ctx ends.
func Open(ctx context.Context, endpoint string) (*Service, error) {
	client, err := sdk.NewDbcClient(endpoint)
	if err != nil {
		return nil, err
	}
	s := &Service{RPC: rpc.NewWithCommitment(endpoint, rpc.CommitmentConfirmed), DBC: client}
	for wait := time.Second; ; wait = min(2*wait, 10*time.Second) {
		op, cancel := context.WithTimeout(ctx, 10*time.Second)
		hash, err := s.RPC.GetGenesisHash(op)
		cancel()
		if err == nil && hash.String() == devnet {
			return s, nil
		}
		if err == nil {
			s.Close()
			return nil, ErrWrongNetwork
		}
		// The error can carry the RPC URL and key, so it stays out of the log.
		slog.Warn("RPC unavailable at startup, retrying", "wait", wait.String())
		select {
		case <-ctx.Done():
			s.Close()
			return nil, ErrNoRPC
		case <-time.After(wait):
		}
	}
}

// Close releases the service's network clients.
func (s *Service) Close() { s.DBC.Close(); s.RPC.Close() }

// Market binds one pair of fee recipients to a config and SPL mint.
type Market struct {
	Builder, Artist, Config, Mint solana.PublicKey
	QuoteMint                     solana.PublicKey `json:"quoteMint,omitzero"`
}

var tide = solana.MustPublicKeyFromBase58("HCfvqQtAs7nrJ8BfaFNkaRqWMtiLiEn84qZYxB3mKL7A")
var treasury = solana.MustPublicKeyFromBase58("DjYdSSekAf3JXmCQTmZrQHZZV1aWCRzQo8LX9uhEN58h")

// ParentSymbol names the quote token, or is empty for SOL and unknown mints.
func (m Market) ParentSymbol() string {
	p, _ := parentOf(m.QuoteMint)
	return p.Symbol
}

// QuoteDecimals is nine for SOL and the parent mint's own decimals otherwise.
func (m Market) QuoteDecimals() uint8 {
	if p, ok := parentOf(m.QuoteMint); ok {
		return p.Decimals
	}
	return 9
}

func (m Market) quoteScale() int64 { return int64(pow10(m.QuoteDecimals())) }

func (m Market) quote() solana.PublicKey {
	if m.QuoteMint.IsZero() {
		return solana.WrappedSol
	}
	return m.QuoteMint
}

// Pool derives the canonical DBC market address.
func (m Market) Pool() (solana.PublicKey, error) {
	return helpers.FindDbcPoolPDA(m.quote(), m.Mint, m.Config)
}

func (m Market) validate() error {
	if !m.QuoteMint.IsZero() && (m.ParentSymbol() == "" || m.Artist != treasury) {
		return errors.New("unsupported parent or treasury")
	}
	seen := map[solana.PublicKey]bool{m.quote(): true}
	for _, k := range []solana.PublicKey{m.Builder, m.Artist, m.Config, m.Mint} {
		if k.IsZero() || !k.IsOnCurve() || seen[k] {
			return errors.New("expected four distinct nonzero signer addresses")
		}
		seen[k] = true
	}
	return nil
}

func preset() (dbc.ConfigParameters, error) {
	return Market{}.curve(threshold)
}
func (m Market) curve(target uint64) (dbc.ConfigParameters, error) {
	return sdk.BuildCurve(dbc.ConfigParameters{
		PoolFees:     dbc.PoolFeeParameters{BaseFee: dbc.BaseFeeParameters{CliffFeeNumerator: feeNumerator}},
		TokenDecimal: 6, TokenUpdateAuthority: 1, // Immutable metadata.
		MigrationOption:                           1, // DAMM v2, fixed 25 bps option zero.
		MigrationQuoteThreshold:                   target,
		CreatorTradingFeePercentage:               builderPercent,
		CreatorPermanentLockedLiquidityPercentage: builderPercent,
		PartnerPermanentLockedLiquidityPercentage: artistPercent,
	}, supply, 2500)
}

// ConfigInstructions builds the first transaction for the builder and fresh config signer.
func (s *Service) ConfigInstructions(ctx context.Context, m Market) ([]solana.Instruction, error) {
	if err := m.validate(); err != nil {
		return nil, err
	}
	target, err := s.graduationTarget(ctx, m)
	if err != nil {
		return nil, err
	}
	return s.ConfigWithTarget(ctx, m, target)
}

// ConfigWithTarget lets an unlisted parent use another accepted target.
func (s *Service) ConfigWithTarget(ctx context.Context, m Market, target uint64) ([]solana.Instruction, error) {
	if err := m.validate(); err != nil {
		return nil, err
	}
	if q, ok := parentOf(m.QuoteMint); ok && !q.Accepts(target) || !ok && target != threshold {
		return nil, Invalid("unsupported graduation target")
	}
	p, err := m.curve(target)
	if err != nil {
		return nil, err
	}
	ix, err := s.DBC.CreateConfig(ctx, sdk.CreateConfigParams{Config: m.Config, Payer: m.Builder, FeeClaimer: m.Artist, LeftoverReceiver: m.Artist, QuoteMint: m.quote(), ConfigParameters: p})
	if err != nil {
		return nil, err
	}
	return []solana.Instruction{ix}, nil
}

// PoolInstructions refuses to launch against a substituted config.
func (s *Service) PoolInstructions(ctx context.Context, m Market, name, symbol, uri string) ([]solana.Instruction, error) {
	c, err := s.Config(ctx, m)
	if err != nil {
		return nil, err
	}
	if p, ok := parentOf(m.QuoteMint); ok && !p.Accepts(c.MigrationQuoteThreshold) {
		return nil, Invalid("config does not use a supported graduation target")
	}
	return s.DBC.CreatePool(ctx, sdk.CreatePoolParams{Payer: m.Builder, PoolCreator: m.Builder, Config: m.Config, BaseMint: m.Mint, Name: name, Symbol: symbol, URI: uri})
}

// Config verifies the on-chain economics, including both independent liquidity allocations.
func (s *Service) Config(ctx context.Context, m Market) (*common.PoolConfig, error) {
	if err := m.validate(); err != nil {
		return nil, err
	}
	c, err := s.DBC.GetPoolConfig(ctx, m.Config)
	if err != nil {
		return nil, err
	}
	if err = m.check(c); err != nil {
		return nil, fmt.Errorf("config %s: %w", m.Config, err)
	}
	return c, nil
}

func checkConfig(c *common.PoolConfig, artist solana.PublicKey) error {
	return Market{Artist: artist}.check(c)
}
func (m Market) check(c *common.PoolConfig) error {
	artist := m.Artist
	target := uint64(threshold)
	if m.ParentSymbol() != "" {
		target = c.MigrationQuoteThreshold
		_, unlisted := learned.Load(m.QuoteMint)
		q, _ := parentOf(m.QuoteMint)
		if target == 0 || (unlisted && !q.Accepts(target)) || (!unlisted && target > supply) {
			return errors.New("invalid parent threshold")
		}
	}
	p, err := m.curve(target)
	if err != nil {
		return err
	}
	if c.QuoteMint != m.quote() || c.FeeClaimer != artist || c.LeftoverReceiver != artist {
		return errors.New("unexpected quote or beneficiary")
	}
	if c.TokenType != 0 ||
		c.QuoteTokenFlag != 0 ||
		c.TokenUpdateAuthority != 1 ||
		c.TokenDecimal != 6 ||
		c.FixedTokenSupplyFlag != 1 ||
		c.PreMigrationTokenSupply != supply ||
		c.PostMigrationTokenSupply != supply ||
		c.TransferFeeFlag != 0 ||
		c.TransferFeeBasisPoints != 0 ||
		c.LockedVestingConfig != (dbc.LockedVestingConfig{}) {
		return errors.New("unexpected token policy")
	}
	if c.PoolFees != (dbc.PoolFeesConfig{BaseFee: dbc.BaseFeeConfig{CliffFeeNumerator: feeNumerator}}) ||
		c.CollectFeeMode != 0 ||
		c.CreatorTradingFeePercentage != builderPercent ||
		c.EnableFirstSwapWithMinFee != 0 ||
		c.PoolCreationFee != 0 ||
		c.ActivationType != 0 {
		return errors.New("unexpected trading fee policy")
	}
	if c.PartnerPermanentLockedLiquidityPercentage != artistPercent ||
		c.CreatorPermanentLockedLiquidityPercentage != builderPercent ||
		c.PartnerLiquidityPercentage != 0 ||
		c.CreatorLiquidityPercentage != 0 ||
		c.PartnerLiquidityVestingInfo != (dbc.LiquidityVestingInfo{}) ||
		c.CreatorLiquidityVestingInfo != (dbc.LiquidityVestingInfo{}) {
		return errors.New("unexpected migration allocations")
	}
	if c.MigrationOption != 1 ||
		c.MigrationFeeOption != 0 ||
		c.MigrationFeePercentage != 0 ||
		c.CreatorMigrationFeePercentage != 0 ||
		c.MigrationQuoteThreshold != target ||
		c.MigratedCompoundingFeeBps != 0 ||
		c.MigratedPoolFeeBps != 0 || c.MigratedDynamicFee != 0 || c.MigratedCollectFeeMode != 0 ||
		c.MigratedPoolBaseFeeMode != 0 || c.MigratedPoolBaseFeeBytes != [16]byte{} {
		return errors.New("unexpected migration policy")
	}
	var curve [20]dbc.LiquidityDistributionConfig
	curve[0] = dbc.LiquidityDistributionConfig(p.Curve[0])
	if c.SqrtStartPrice != p.SqrtStartPrice || c.Curve != curve || c.MigrationSqrtPrice != curve[0].SqrtPrice {
		return errors.New("unexpected curve")
	}
	return nil
}
