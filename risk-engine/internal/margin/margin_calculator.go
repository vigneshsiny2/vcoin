package margin

import (
	"github.com/shopspring/decimal"

	"vcoins/risk-engine/domain"
)

var (
	atRiskThreshold     = decimal.NewFromFloat(0.70)
	marginCallThreshold = decimal.NewFromFloat(0.80)
	liquidationThreshold = decimal.NewFromInt(1)
)

// Calculator performs deterministic margin calculations.
type Calculator struct{}

func NewCalculator() *Calculator { return &Calculator{} }

// CalculateMarginInfo computes full margin info for a single isolated position.
func (c *Calculator) CalculateMarginInfo(
	pos domain.Position,
	currentPrice decimal.Decimal,
	risk domain.RiskParameters,
	userFuturesBalance decimal.Decimal,
) *domain.MarginInfo {
	info := &domain.MarginInfo{
		UserID:     pos.UserID,
		Symbol:     pos.Symbol,
		MarginType: pos.MarginType,
		Leverage:   pos.Leverage,
	}

	lev := decimal.NewFromInt(int64(pos.Leverage))
	info.PositionValue = pos.Quantity.Mul(currentPrice)

	// Initial and maintenance margins.
	info.InitialMargin = info.PositionValue.Div(lev)
	info.MaintenanceMargin = info.PositionValue.Mul(risk.MaintenanceMarginRate)

	// Unrealized PnL.
	if pos.Side == domain.PositionSideLong {
		info.UnrealizedPnL = currentPrice.Sub(pos.EntryPrice).Mul(pos.Quantity)
	} else {
		info.UnrealizedPnL = pos.EntryPrice.Sub(currentPrice).Mul(pos.Quantity)
	}

	// Margin balance.
	if pos.MarginType == domain.MarginTypeIsolated {
		info.MarginBalance = pos.Margin.Add(info.UnrealizedPnL)
	} else {
		// Cross margin: total futures balance + all positions' unrealized PnL.
		info.MarginBalance = userFuturesBalance.Add(info.UnrealizedPnL)
	}

	// Margin ratio = maintenanceMargin / marginBalance.
	if info.MarginBalance.IsPositive() {
		info.MarginRatio = info.MaintenanceMargin.Div(info.MarginBalance)
	} else {
		info.MarginRatio = decimal.NewFromInt(999) // effectively liquidatable
	}

	// Liquidation price.
	info.LiquidationPrice = c.CalculateLiquidationPrice(pos, risk)

	// Bankruptcy price.
	info.BankruptcyPrice = c.CalculateBankruptcyPrice(pos)

	// Thresholds.
	info.IsAtRisk = info.MarginRatio.GreaterThanOrEqual(atRiskThreshold)
	info.IsMarginCall = info.MarginRatio.GreaterThanOrEqual(marginCallThreshold)
	info.IsLiquidatable = info.MarginRatio.GreaterThanOrEqual(liquidationThreshold)

	return info
}

// CalculateLiquidationPrice computes at what price the position gets liquidated.
//
//	LONG:  entryPrice × (1 − 1/leverage + maintenanceMarginRate)
//	SHORT: entryPrice × (1 + 1/leverage − maintenanceMarginRate)
func (c *Calculator) CalculateLiquidationPrice(pos domain.Position, risk domain.RiskParameters) decimal.Decimal {
	one := decimal.NewFromInt(1)
	lev := decimal.NewFromInt(int64(pos.Leverage))
	invLev := one.Div(lev)

	if pos.Side == domain.PositionSideLong {
		return pos.EntryPrice.Mul(one.Sub(invLev).Add(risk.MaintenanceMarginRate))
	}
	return pos.EntryPrice.Mul(one.Add(invLev).Sub(risk.MaintenanceMarginRate))
}

// CalculateBankruptcyPrice computes the price at which margin is fully consumed.
//
//	LONG:  entryPrice × (1 − 1/leverage)
//	SHORT: entryPrice × (1 + 1/leverage)
func (c *Calculator) CalculateBankruptcyPrice(pos domain.Position) decimal.Decimal {
	one := decimal.NewFromInt(1)
	lev := decimal.NewFromInt(int64(pos.Leverage))
	invLev := one.Div(lev)

	if pos.Side == domain.PositionSideLong {
		return pos.EntryPrice.Mul(one.Sub(invLev))
	}
	return pos.EntryPrice.Mul(one.Add(invLev))
}

// CalculateLiquidationLoss computes loss and insurance fee at liquidation.
func (c *Calculator) CalculateLiquidationLoss(
	pos domain.Position,
	liquidationPrice decimal.Decimal,
	liqFeeRate decimal.Decimal,
) (lossAmount, insuranceFee decimal.Decimal) {
	if pos.Side == domain.PositionSideLong {
		lossAmount = liquidationPrice.Sub(pos.EntryPrice).Mul(pos.Quantity)
	} else {
		lossAmount = pos.EntryPrice.Sub(liquidationPrice).Mul(pos.Quantity)
	}
	insuranceFee = pos.Quantity.Mul(liquidationPrice).Mul(liqFeeRate).Abs()
	return lossAmount, insuranceFee
}

// CalculateADLRanking sorts positions by ADL priority (highest first).
//
//	ADL score = profitRatio × leverageRatio
//	profitRatio = unrealizedPnL / (entryPrice × quantity)
//	leverageRatio = leverage / maxLeverage
func (c *Calculator) CalculateADLRanking(
	positions []domain.Position,
	prices map[string]decimal.Decimal,
	maxLeverage int,
) []domain.ADLRankedPosition {
	maxLev := decimal.NewFromInt(int64(maxLeverage))
	ranked := make([]domain.ADLRankedPosition, 0, len(positions))

	for _, pos := range positions {
		cp, ok := prices[pos.Symbol]
		if !ok {
			continue
		}

		// Unrealized PnL.
		var pnl decimal.Decimal
		if pos.Side == domain.PositionSideLong {
			pnl = cp.Sub(pos.EntryPrice).Mul(pos.Quantity)
		} else {
			pnl = pos.EntryPrice.Sub(cp).Mul(pos.Quantity)
		}

		notional := pos.EntryPrice.Mul(pos.Quantity)
		profitRatio := decimal.Zero
		if notional.IsPositive() {
			profitRatio = pnl.Div(notional)
		}

		leverageRatio := decimal.NewFromInt(int64(pos.Leverage)).Div(maxLev)
		score := profitRatio.Mul(leverageRatio)

		ranked = append(ranked, domain.ADLRankedPosition{
			Position:      pos,
			ProfitRatio:   profitRatio,
			LeverageRatio: leverageRatio,
			ADLScore:      score,
		})
	}

	// Sort descending by ADLScore.
	for i := 0; i < len(ranked); i++ {
		for j := i + 1; j < len(ranked); j++ {
			if ranked[j].ADLScore.GreaterThan(ranked[i].ADLScore) {
				ranked[i], ranked[j] = ranked[j], ranked[i]
			}
		}
	}

	for i := range ranked {
		ranked[i].Rank = i + 1
	}

	return ranked
}

// CalculateCrossMarginLiquidationPrice computes liquidation for cross margin.
// For cross margin, the total wallet balance serves as margin for all positions.
func (c *Calculator) CalculateCrossMarginLiquidationPrice(
	pos domain.Position,
	totalWalletBalance decimal.Decimal,
	totalUnrealizedPnLOther decimal.Decimal,
	totalMaintenanceMarginOther decimal.Decimal,
	risk domain.RiskParameters,
) decimal.Decimal {
	// Available balance for this position = wallet + otherPnL - otherMM - otherInitial
	availableMargin := totalWalletBalance.Add(totalUnrealizedPnLOther).Sub(totalMaintenanceMarginOther)

	// For a LONG: liqPrice = (entryPrice × qty - availableMargin) / (qty × (1 - mmr))
	// For a SHORT: liqPrice = (entryPrice × qty + availableMargin) / (qty × (1 + mmr))
	one := decimal.NewFromInt(1)
	notional := pos.EntryPrice.Mul(pos.Quantity)
	mmr := risk.MaintenanceMarginRate

	if pos.Side == domain.PositionSideLong {
		denom := pos.Quantity.Mul(one.Sub(mmr))
		if denom.IsZero() {
			return decimal.Zero
		}
		return notional.Sub(availableMargin).Div(denom)
	}
	denom := pos.Quantity.Mul(one.Add(mmr))
	if denom.IsZero() {
		return decimal.Zero
	}
	return notional.Add(availableMargin).Div(denom)
}

// CalculateFundingFee computes the funding fee for a single position.
//
//	fundingFee = quantity × markPrice × fundingRate
//	LONG + positive rate → user PAYS (debit)
//	LONG + negative rate → user RECEIVES (credit)
//	SHORT + positive rate → user RECEIVES (credit)
//	SHORT + negative rate → user PAYS (debit)
func (c *Calculator) CalculateFundingFee(
	pos domain.Position,
	markPrice, fundingRate decimal.Decimal,
) (feeAmount decimal.Decimal, direction domain.FundDirection) {
	feeAmount = pos.Quantity.Mul(markPrice).Mul(fundingRate).Abs()

	isLong := pos.Side == domain.PositionSideLong
	isPositiveRate := fundingRate.IsPositive()

	if (isLong && isPositiveRate) || (!isLong && !isPositiveRate) {
		direction = domain.FundDirectionDebit // user pays
	} else {
		direction = domain.FundDirectionCredit // user receives
	}
	return feeAmount, direction
}
