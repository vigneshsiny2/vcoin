package validation

import (
	"fmt"

	"github.com/shopspring/decimal"

	"vcoins/order-service/domain"
)

// ValidateSpotOrder validates a spot order against symbol filters and user balance.
func ValidateSpotOrder(order *domain.Order, userBalance decimal.Decimal, info domain.SymbolInfo) error {
	if err := validateCommon(order, info); err != nil {
		return err
	}

	// Balance check.
	if order.Side == domain.SideBuy {
		// BUY: user needs enough quote (USDT) for quantity * price * (1 + feeRate).
		// The caller must pass the quote balance. Price is set before calling this.
		price := order.FillPrice
		if order.Price != nil && !order.Price.IsZero() {
			price = *order.Price
		}
		if price.IsZero() {
			return &domain.OrderError{Code: domain.ErrCodeInvalidPrice, Message: "price required for balance check"}
		}
		// Cost without fee (fee is calculated separately and added by executor).
		cost := order.Quantity.Mul(price)
		if userBalance.LessThan(cost) {
			return &domain.OrderError{
				Code:    domain.ErrCodeInsufficientBalance,
				Message: fmt.Sprintf("insufficient balance: need %s, have %s", cost.StringFixed(8), userBalance.StringFixed(8)),
			}
		}
	} else {
		// SELL: user needs enough base asset.
		if userBalance.LessThan(order.Quantity) {
			return &domain.OrderError{
				Code:    domain.ErrCodeInsufficientBalance,
				Message: fmt.Sprintf("insufficient %s balance: need %s, have %s", info.BaseAsset, order.Quantity.StringFixed(8), userBalance.StringFixed(8)),
			}
		}
	}

	return nil
}

// ValidateFuturesOrder validates a futures order against margin and risk parameters.
func ValidateFuturesOrder(
	order *domain.Order,
	userMargin decimal.Decimal,
	info domain.SymbolInfo,
	risk domain.RiskParameters,
	existingPositionQty decimal.Decimal,
) error {
	if err := validateCommon(order, info); err != nil {
		return err
	}

	// Leverage check.
	if order.Leverage > risk.MaxLeverage {
		return &domain.OrderError{
			Code:    domain.ErrCodeExceedsMaxLeverage,
			Message: fmt.Sprintf("leverage %d exceeds max %d", order.Leverage, risk.MaxLeverage),
		}
	}
	if order.Leverage < 1 {
		order.Leverage = 1
	}

	// Required margin = (quantity * price) / leverage.
	price := order.FillPrice
	if order.Price != nil && !order.Price.IsZero() {
		price = *order.Price
	}
	if price.IsZero() {
		return &domain.OrderError{Code: domain.ErrCodeInvalidPrice, Message: "price required for margin check"}
	}

	lev := decimal.NewFromInt(int64(order.Leverage))
	requiredMargin := order.Quantity.Mul(price).Div(lev)

	if userMargin.LessThan(requiredMargin) {
		return &domain.OrderError{
			Code:    domain.ErrCodeInsufficientMargin,
			Message: fmt.Sprintf("insufficient margin: need %s, have %s", requiredMargin.StringFixed(8), userMargin.StringFixed(8)),
		}
	}

	// Position size check.
	totalPosition := existingPositionQty.Add(order.Quantity).Mul(price)
	if totalPosition.GreaterThan(risk.MaxPositionSizeUSDT) {
		return &domain.OrderError{
			Code:    domain.ErrCodeExceedsMaxPosition,
			Message: fmt.Sprintf("total position %s exceeds max %s USDT", totalPosition.StringFixed(2), risk.MaxPositionSizeUSDT.StringFixed(2)),
		}
	}

	return nil
}

// ValidateOrderSize normalizes quantity to valid step size.
func ValidateOrderSize(quantity decimal.Decimal, info domain.SymbolInfo) (decimal.Decimal, error) {
	if quantity.LessThan(info.MinQty) {
		return decimal.Zero, &domain.OrderError{
			Code:    domain.ErrCodeInvalidQuantity,
			Message: fmt.Sprintf("quantity %s below minimum %s", quantity.StringFixed(8), info.MinQty.StringFixed(8)),
		}
	}
	if quantity.GreaterThan(info.MaxQty) {
		return decimal.Zero, &domain.OrderError{
			Code:    domain.ErrCodeInvalidQuantity,
			Message: fmt.Sprintf("quantity %s exceeds maximum %s", quantity.StringFixed(8), info.MaxQty.StringFixed(8)),
		}
	}

	// Round to valid step size.
	if !info.StepSize.IsZero() {
		remainder := quantity.Mod(info.StepSize)
		if !remainder.IsZero() {
			quantity = quantity.Sub(remainder)
		}
	}

	return quantity, nil
}

// ValidatePrice checks tick size and deviation from current price.
func ValidatePrice(price, currentPrice decimal.Decimal, info domain.SymbolInfo) error {
	if price.LessThanOrEqual(decimal.Zero) {
		return &domain.OrderError{Code: domain.ErrCodeInvalidPrice, Message: "price must be positive"}
	}

	// Tick size.
	if !info.TickSize.IsZero() {
		remainder := price.Mod(info.TickSize)
		if !remainder.IsZero() {
			return &domain.OrderError{
				Code:    domain.ErrCodeInvalidPrice,
				Message: fmt.Sprintf("price %s does not match tick size %s", price.StringFixed(8), info.TickSize.StringFixed(8)),
			}
		}
	}

	// Max deviation from current price.
	if !currentPrice.IsZero() && !info.MaxPriceDeviation.IsZero() {
		deviation := price.Sub(currentPrice).Abs().Div(currentPrice)
		if deviation.GreaterThan(info.MaxPriceDeviation) {
			return &domain.OrderError{
				Code:    domain.ErrCodeInvalidPrice,
				Message: fmt.Sprintf("price deviation %.2f%% exceeds max %.2f%%", deviation.Mul(decimal.NewFromInt(100)).InexactFloat64(), info.MaxPriceDeviation.Mul(decimal.NewFromInt(100)).InexactFloat64()),
			}
		}
	}

	return nil
}

// ───────────────────────────────────────────────────────────────────────────

func validateCommon(order *domain.Order, info domain.SymbolInfo) error {
	// Symbol trading check.
	if !info.IsTrading {
		return &domain.OrderError{Code: domain.ErrCodeInvalidSymbol, Message: fmt.Sprintf("symbol %s is not trading", order.Symbol)}
	}

	// Quantity validation + normalization.
	q, err := ValidateOrderSize(order.Quantity, info)
	if err != nil {
		return err
	}
	order.Quantity = q

	// Price validation for limit orders.
	if order.OrderType == domain.OrderTypeLimit || order.OrderType == domain.OrderTypeStopLimit || order.OrderType == domain.OrderTypeTakeProfit {
		if order.Price == nil || order.Price.IsZero() {
			return &domain.OrderError{Code: domain.ErrCodeInvalidPrice, Message: "price required for limit orders"}
		}
	}

	// Stop price required for stop-limit and take-profit.
	if order.OrderType == domain.OrderTypeStopLimit || order.OrderType == domain.OrderTypeTakeProfit {
		if order.StopPrice == nil || order.StopPrice.IsZero() {
			return &domain.OrderError{Code: domain.ErrCodeInvalidPrice, Message: "stop_price required for stop/take-profit orders"}
		}
	}

	return nil
}
