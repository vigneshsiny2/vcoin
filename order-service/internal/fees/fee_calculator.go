package fees

import (
	"github.com/shopspring/decimal"

	"vcoins/order-service/domain"
)

// FeeTier maps volume thresholds to maker/taker rates.
type FeeTier struct {
	MinVolume decimal.Decimal
	MaxVolume decimal.Decimal
	MakerRate decimal.Decimal
	TakerRate decimal.Decimal
}

var spotFeeTiers = []FeeTier{
	{MinVolume: decimal.Zero, MaxVolume: decimal.NewFromInt(10_000), MakerRate: decimal.NewFromFloat(0.0010), TakerRate: decimal.NewFromFloat(0.0010)},
	{MinVolume: decimal.NewFromInt(10_000), MaxVolume: decimal.NewFromInt(50_000), MakerRate: decimal.NewFromFloat(0.0008), TakerRate: decimal.NewFromFloat(0.0010)},
	{MinVolume: decimal.NewFromInt(50_000), MaxVolume: decimal.NewFromInt(200_000), MakerRate: decimal.NewFromFloat(0.0006), TakerRate: decimal.NewFromFloat(0.0008)},
	{MinVolume: decimal.NewFromInt(200_000), MaxVolume: decimal.NewFromInt(1_000_000_000), MakerRate: decimal.NewFromFloat(0.0004), TakerRate: decimal.NewFromFloat(0.0006)},
}

var futuresFeeTiers = []FeeTier{
	{MinVolume: decimal.Zero, MaxVolume: decimal.NewFromInt(10_000), MakerRate: decimal.NewFromFloat(0.0002), TakerRate: decimal.NewFromFloat(0.0004)},
	{MinVolume: decimal.NewFromInt(10_000), MaxVolume: decimal.NewFromInt(50_000), MakerRate: decimal.NewFromFloat(0.0001), TakerRate: decimal.NewFromFloat(0.0003)},
	{MinVolume: decimal.NewFromInt(50_000), MaxVolume: decimal.NewFromInt(200_000), MakerRate: decimal.NewFromFloat(0.0001), TakerRate: decimal.NewFromFloat(0.0002)},
	{MinVolume: decimal.NewFromInt(200_000), MaxVolume: decimal.NewFromInt(1_000_000_000), MakerRate: decimal.Zero, TakerRate: decimal.NewFromFloat(0.0002)},
}

// FeeCalculator computes trading fees based on volume tiers.
type FeeCalculator struct{}

func NewFeeCalculator() *FeeCalculator { return &FeeCalculator{} }

// GetFeeRate returns the taker fee rate for the user based on 30-day volume.
// In production, volume would be fetched from a volume tracking service.
func (fc *FeeCalculator) GetFeeRate(volume30d decimal.Decimal, marketType domain.MarketType) decimal.Decimal {
	tiers := spotFeeTiers
	if marketType == domain.MarketTypeFutures {
		tiers = futuresFeeTiers
	}

	for _, tier := range tiers {
		if volume30d.GreaterThanOrEqual(tier.MinVolume) && volume30d.LessThan(tier.MaxVolume) {
			return tier.TakerRate
		}
	}

	// Fallback to highest tier.
	return tiers[len(tiers)-1].TakerRate
}

// CalculateFee computes the fee amount and determines the fee currency.
//
//	Spot BUY  → fee in base asset (e.g. BTC)
//	Spot SELL → fee in quote asset (e.g. USDT)
//	Futures   → fee always in USDT
func (fc *FeeCalculator) CalculateFee(
	quantity, price, feeRate decimal.Decimal,
	side domain.Side,
	marketType domain.MarketType,
	baseAsset, quoteAsset string,
) (feeAmount decimal.Decimal, feeCurrency string) {
	notional := quantity.Mul(price)

	if marketType == domain.MarketTypeFutures {
		return notional.Mul(feeRate), quoteAsset
	}

	// Spot.
	if side == domain.SideBuy {
		// Fee charged on the quantity received (base asset).
		return quantity.Mul(feeRate), baseAsset
	}
	// Spot SELL — fee charged on the proceeds (quote asset).
	return notional.Mul(feeRate), quoteAsset
}
