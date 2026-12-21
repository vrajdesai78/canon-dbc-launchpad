package launch

import (
	"bytes"
	"context"
	"errors"
	"math/big"
	"strconv"

	"github.com/MeteoraAg/dbc-go/common"
	"github.com/MeteoraAg/dbc-go/helpers"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

// MarketStats holds indicative amounts in whole tokens, never fiat or swap limits.
type MarketStats struct {
	Price     string           `json:"price"`
	Cap       string           `json:"estimatedMarketCap"`
	FDV       string           `json:"fdv"`
	Supply    string           `json:"supply"`
	Float     string           `json:"estimatedFloat"`
	Base      string           `json:"baseReserve"`
	Quote     string           `json:"quoteReserve"`
	Liquidity string           `json:"liquidity"`
	Pool      solana.PublicKey `json:"pool"`
	Slot      string           `json:"slot"`
}

func units(n uint64, scale int64) *big.Rat {
	return new(big.Rat).SetFrac(new(big.Int).SetUint64(n), big.NewInt(scale))
}

// Both venues store sqrt(raw quote / raw base) in Q64.64.
func stats(sqrt *big.Int, quoteScale int64, issued, float uint64, base, quote *big.Rat) MarketStats {
	price := new(big.Rat).SetFrac(new(big.Int).Mul(sqrt, sqrt), new(big.Int).Lsh(big.NewInt(1), 128))
	price.Mul(price, big.NewRat(1000000, quoteScale))
	value := func(n *big.Rat) *big.Rat { return new(big.Rat).Mul(price, n) }
	supply, available := units(issued, 1000000), units(float, 1000000)
	return MarketStats{Price: price.FloatString(16), Cap: value(available).FloatString(12), FDV: value(supply).FloatString(12), Supply: supply.FloatString(6), Float: available.FloatString(6), Base: base.FloatString(6), Quote: quote.FloatString(9), Liquidity: new(big.Rat).Add(value(base), quote).FloatString(12)}
}

// Metrics uses the active venue. A graduated market must never use its frozen curve price.
func (s *Service) Metrics(ctx context.Context, m Market, v Snapshot) (MarketStats, error) {
	var out MarketStats
	pool, e := m.Pool()
	if e != nil {
		return out, e
	}
	scale := int64(1000000000)
	if m.ParentSymbol() != "" {
		scale = 1000000
	}
	issued := v.Issued
	if v.Pool.IsMigrated == 0 {
		if v.Pool.BaseReserve > issued {
			return out, errors.New("reserve exceeds supply")
		}
		sqrt := v.Pool.SqrtPrice
		x := new(big.Int).Lsh(new(big.Int).SetUint64(sqrt.Hi), 64)
		x.Add(x, new(big.Int).SetUint64(sqrt.Lo))
		out = stats(x, scale, issued, issued-v.Pool.BaseReserve, units(v.Pool.BaseReserve, 1000000), units(v.Pool.QuoteReserve, scale))
		out.Pool = pool
		out.Slot = strconv.FormatUint(v.Slot, 10)
		return out, nil
	}
	dest, e := helpers.FindDammV2PoolPDA(solana.MustPublicKeyFromBase58(dammConfig), m.Mint, m.quote())
	if e != nil {
		return out, e
	}
	res, e := s.RPC.GetAccountInfoWithOpts(ctx, dest, &rpc.GetAccountInfoOpts{Commitment: rpc.CommitmentConfirmed})
	if e != nil {
		return out, e
	}
	if res.Value == nil || res.Value.Owner.String() != common.DammV2ProgramID {
		return out, errors.New("unexpected pool")
	}
	d := res.Value.Data.GetBinary()
	q := m.quote()
	if len(d) != 1112 || !bytes.Equal(d[:8], []byte{241, 154, 109, 4, 17, 177, 109, 188}) || !bytes.Equal(d[168:200], m.Mint[:]) || !bytes.Equal(d[200:232], q[:]) {
		return out, errors.New("wrong DAMM pair")
	}
	// Fixed-range non-compounding layout. Price bounds and liquidity exclude outstanding fees.
	l, lo, hi, x := liquidity(d[360:376]), liquidity(d[424:440]), liquidity(d[440:456]), liquidity(d[456:472])
	if x.Sign() == 0 || x.Cmp(lo) < 0 || x.Cmp(hi) > 0 || l.Sign() == 0 {
		return out, errors.New("invalid DAMM range")
	}
	a := new(big.Int).Mul(l, new(big.Int).Sub(hi, x))
	a.Quo(a, new(big.Int).Mul(hi, x))
	b := new(big.Int).Mul(l, new(big.Int).Sub(x, lo))
	b.Rsh(b, 128)
	if !a.IsUint64() || !b.IsUint64() {
		return out, errors.New("invalid reserves")
	}
	out = stats(x, scale, issued, issued, units(a.Uint64(), 1000000), units(b.Uint64(), scale))
	out.Pool = dest
	out.Slot = strconv.FormatUint(res.Context.Slot, 10)
	return out, nil
}
