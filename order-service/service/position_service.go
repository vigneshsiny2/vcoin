package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"vcoins/order-service/domain"
	"vcoins/order-service/events"
	"vcoins/order-service/repository"
)

// PositionService manages futures position lifecycle.
type PositionService struct {
	positionRepo repository.PositionRepository
	publisher    events.OrderEventPublisher
	updatePub    *OrderUpdatePublisher
}

func NewPositionService(
	positionRepo repository.PositionRepository,
	publisher events.OrderEventPublisher,
	updatePub *OrderUpdatePublisher,
) *PositionService {
	return &PositionService{
		positionRepo: positionRepo,
		publisher:    publisher,
		updatePub:    updatePub,
	}
}

// UpdatePosition creates, increases, reduces, or closes a position based on the fill.
func (ps *PositionService) UpdatePosition(
	ctx context.Context,
	fill domain.OrderFill,
	leverage int,
	marginType domain.MarginType,
	risk domain.RiskParameters,
) error {
	existing, _ := ps.positionRepo.GetPosition(ctx, fill.UserID, fill.Symbol)

	if existing == nil {
		return ps.openNewPosition(ctx, fill, leverage, marginType, risk)
	}

	orderSide := fill.Side
	if existing.IsOppositeSide(orderSide) {
		return ps.reduceOrClosePosition(ctx, existing, fill, risk)
	}

	// Same side — increase position.
	return ps.increasePosition(ctx, existing, fill, risk)
}

func (ps *PositionService) openNewPosition(
	ctx context.Context,
	fill domain.OrderFill,
	leverage int,
	marginType domain.MarginType,
	risk domain.RiskParameters,
) error {
	lev := decimal.NewFromInt(int64(leverage))
	margin := fill.Quantity.Mul(fill.Price).Div(lev)

	pos := &domain.Position{
		ID:                uuid.New(),
		UserID:            fill.UserID,
		Symbol:            fill.Symbol,
		Side:              domain.SideFromOrderSide(fill.Side),
		MarginType:        marginType,
		Leverage:          leverage,
		EntryPrice:        fill.Price,
		Quantity:           fill.Quantity,
		Margin:            margin,
		UnrealizedPnL:     decimal.Zero,
		RealizedPnL:       decimal.Zero,
		MaintenanceMargin: fill.Quantity.Mul(fill.Price).Mul(risk.MaintenanceMarginRate),
		Status:            domain.PositionStatusOpen,
		OpenedAt:          time.Now().UTC(),
		UpdatedAt:         time.Now().UTC(),
	}

	pos.LiquidationPrice = CalculateLiquidationPrice(
		pos.Side, pos.EntryPrice, pos.Quantity,
		pos.Margin, risk.MaintenanceMarginRate,
	)

	if err := ps.positionRepo.CreatePosition(ctx, pos); err != nil {
		return fmt.Errorf("create position: %w", err)
	}

	_ = ps.publisher.PublishPositionUpdated(ctx, events.PositionUpdated{
		UserID: pos.UserID.String(), Symbol: pos.Symbol,
		Side: string(pos.Side), Quantity: pos.Quantity,
		EntryPrice: pos.EntryPrice, Margin: pos.Margin,
		LiquidationPrice: pos.LiquidationPrice, Timestamp: time.Now().UTC(),
	})

	ps.updatePub.PublishOrderUpdate(pos.UserID.String(), "position.updated", pos)

	return nil
}

func (ps *PositionService) increasePosition(
	ctx context.Context,
	pos *domain.Position,
	fill domain.OrderFill,
	risk domain.RiskParameters,
) error {
	// Weighted average entry price.
	totalCost := pos.EntryPrice.Mul(pos.Quantity).Add(fill.Price.Mul(fill.Quantity))
	newQty := pos.Quantity.Add(fill.Quantity)
	pos.EntryPrice = totalCost.Div(newQty)
	pos.Quantity = newQty

	lev := decimal.NewFromInt(int64(pos.Leverage))
	pos.Margin = pos.Quantity.Mul(pos.EntryPrice).Div(lev)
	pos.MaintenanceMargin = pos.Quantity.Mul(pos.EntryPrice).Mul(risk.MaintenanceMarginRate)
	pos.LiquidationPrice = CalculateLiquidationPrice(
		pos.Side, pos.EntryPrice, pos.Quantity,
		pos.Margin, risk.MaintenanceMarginRate,
	)
	pos.UpdatedAt = time.Now().UTC()

	if err := ps.positionRepo.UpdatePosition(ctx, pos); err != nil {
		return fmt.Errorf("update position: %w", err)
	}

	_ = ps.publisher.PublishPositionUpdated(ctx, events.PositionUpdated{
		UserID: pos.UserID.String(), Symbol: pos.Symbol,
		Side: string(pos.Side), Quantity: pos.Quantity,
		EntryPrice: pos.EntryPrice, Margin: pos.Margin,
		LiquidationPrice: pos.LiquidationPrice, Timestamp: time.Now().UTC(),
	})

	return nil
}

func (ps *PositionService) reduceOrClosePosition(
	ctx context.Context,
	pos *domain.Position,
	fill domain.OrderFill,
	risk domain.RiskParameters,
) error {
	pnl := CalculateRealizedPnL(pos.Side, pos.EntryPrice, fill.Price, fill.Quantity)

	if fill.Quantity.GreaterThanOrEqual(pos.Quantity) {
		// Full close (or flip — we close for now, flip is separate order).
		pos.RealizedPnL = pos.RealizedPnL.Add(pnl)
		pos.Quantity = decimal.Zero
		pos.Margin = decimal.Zero
		pos.Status = domain.PositionStatusClosed
		now := time.Now().UTC()
		pos.ClosedAt = &now
		pos.UpdatedAt = now

		if err := ps.positionRepo.UpdatePosition(ctx, pos); err != nil {
			return fmt.Errorf("close position: %w", err)
		}

		_ = ps.publisher.PublishPositionClosed(ctx, events.PositionClosed{
			UserID: pos.UserID.String(), Symbol: pos.Symbol,
			RealizedPnL: pos.RealizedPnL, Timestamp: now,
		})
		ps.updatePub.PublishOrderUpdate(pos.UserID.String(), "position.closed", pos)
	} else {
		// Partial reduce.
		pos.RealizedPnL = pos.RealizedPnL.Add(pnl)
		pos.Quantity = pos.Quantity.Sub(fill.Quantity)

		lev := decimal.NewFromInt(int64(pos.Leverage))
		pos.Margin = pos.Quantity.Mul(pos.EntryPrice).Div(lev)
		pos.MaintenanceMargin = pos.Quantity.Mul(pos.EntryPrice).Mul(risk.MaintenanceMarginRate)
		pos.LiquidationPrice = CalculateLiquidationPrice(
			pos.Side, pos.EntryPrice, pos.Quantity,
			pos.Margin, risk.MaintenanceMarginRate,
		)
		pos.UpdatedAt = time.Now().UTC()

		if err := ps.positionRepo.UpdatePosition(ctx, pos); err != nil {
			return fmt.Errorf("reduce position: %w", err)
		}

		_ = ps.publisher.PublishPositionUpdated(ctx, events.PositionUpdated{
			UserID: pos.UserID.String(), Symbol: pos.Symbol,
			Side: string(pos.Side), Quantity: pos.Quantity,
			EntryPrice: pos.EntryPrice, Margin: pos.Margin,
			LiquidationPrice: pos.LiquidationPrice, Timestamp: time.Now().UTC(),
		})
		ps.updatePub.PublishOrderUpdate(pos.UserID.String(), "position.updated", pos)
	}

	return nil
}

// GetUserPositions returns all open positions for a user.
func (ps *PositionService) GetUserPositions(ctx context.Context, userID string) ([]domain.Position, error) {
	uid, _ := uuid.Parse(userID)
	return ps.positionRepo.GetUserOpenPositions(ctx, uid)
}

// GetPosition returns a single position by user and symbol.
func (ps *PositionService) GetPosition(ctx context.Context, userID, symbol string) (*domain.Position, error) {
	uid, _ := uuid.Parse(userID)
	return ps.positionRepo.GetPosition(ctx, uid, symbol)
}

// ═══════════════════════════════════════════════════════════════════════════
// Pure calculation functions
// ═══════════════════════════════════════════════════════════════════════════

// CalculateLiquidationPrice computes at what price the position gets liquidated.
//
//	LONG:  liqPrice = entryPrice × (1 − margin/(qty×entryPrice) + mmr)
//	SHORT: liqPrice = entryPrice × (1 + margin/(qty×entryPrice) − mmr)
func CalculateLiquidationPrice(
	side domain.PositionSide,
	entryPrice, quantity, margin, mmr decimal.Decimal,
) decimal.Decimal {
	notional := quantity.Mul(entryPrice)
	if notional.IsZero() {
		return decimal.Zero
	}
	ratio := margin.Div(notional)

	if side == domain.PositionSideLong {
		return entryPrice.Mul(decimal.NewFromInt(1).Sub(ratio).Add(mmr))
	}
	return entryPrice.Mul(decimal.NewFromInt(1).Add(ratio).Sub(mmr))
}

// CalculateUnrealizedPnL computes mark-to-market P&L.
//
//	LONG:  (currentPrice − entryPrice) × quantity
//	SHORT: (entryPrice − currentPrice) × quantity
func CalculateUnrealizedPnL(
	side domain.PositionSide,
	entryPrice, currentPrice, quantity decimal.Decimal,
) decimal.Decimal {
	if side == domain.PositionSideLong {
		return currentPrice.Sub(entryPrice).Mul(quantity)
	}
	return entryPrice.Sub(currentPrice).Mul(quantity)
}

// CalculateRealizedPnL computes realized P&L for a partial/full close.
func CalculateRealizedPnL(
	side domain.PositionSide,
	entryPrice, exitPrice, quantity decimal.Decimal,
) decimal.Decimal {
	return CalculateUnrealizedPnL(side, entryPrice, exitPrice, quantity)
}

// CalculateMarginRatio computes maintenanceMargin / (margin + unrealizedPnL).
func CalculateMarginRatio(
	maintenanceMargin, margin, unrealizedPnL decimal.Decimal,
) decimal.Decimal {
	equity := margin.Add(unrealizedPnL)
	if equity.IsZero() {
		return decimal.NewFromInt(999) // sentinel: about to be liquidated
	}
	return maintenanceMargin.Div(equity)
}
