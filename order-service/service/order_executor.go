package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"

	"vcoins/order-service/domain"
	"vcoins/order-service/events"
	"vcoins/order-service/internal/fees"
	"vcoins/order-service/internal/statemachine"
	"vcoins/order-service/internal/validation"
	"vcoins/order-service/repository"
)

const (
	balanceLockTTL  = 5 * time.Second
	priceStaleness  = 2 * time.Second
	balanceLockKey  = "balance_lock:%s:%s" // userID:currency
)

// LedgerClient is an interface for calling the ledger service.
type LedgerClient interface {
	ProcessTradeFill(ctx context.Context, req TradeFillRequest) (string, error)
	GetUserBalance(ctx context.Context, userID, currency string) (decimal.Decimal, error)
	GetUserFuturesMargin(ctx context.Context, userID, currency string) (decimal.Decimal, error)
}

// PriceFeedClient reads current prices from the price feed (Redis).
type PriceFeedClient interface {
	GetTick(ctx context.Context, symbol string) (*domain.PriceTick, error)
}

// TradeFillRequest is sent to the ledger service.
type TradeFillRequest struct {
	ReferenceID  string          `json:"reference_id"`
	UserID       string          `json:"user_id"`
	Symbol       string          `json:"symbol"`
	Side         string          `json:"side"`
	MarketType   string          `json:"market_type"`
	Quantity     decimal.Decimal `json:"quantity"`
	Price        decimal.Decimal `json:"price"`
	Fee          decimal.Decimal `json:"fee"`
	FeeCurrency  string          `json:"fee_currency"`
	BaseAsset    string          `json:"base_asset"`
	QuoteAsset   string          `json:"quote_asset"`
}

// SymbolInfoProvider provides exchange-info style filters.
type SymbolInfoProvider interface {
	GetSymbolInfo(ctx context.Context, symbol string) (*domain.SymbolInfo, error)
	GetRiskParameters(ctx context.Context, symbol string) (*domain.RiskParameters, error)
}

// ────────────────────────────────────────────────────────────────────────────

// OrderExecutor is the core execution engine.
type OrderExecutor struct {
	orderRepo      repository.OrderRepository
	positionRepo   repository.PositionRepository
	ledger         LedgerClient
	priceFeed      PriceFeedClient
	symbolInfo     SymbolInfoProvider
	feeCalc        *fees.FeeCalculator
	publisher      events.OrderEventPublisher
	updatePub      *OrderUpdatePublisher
	positionSvc    *PositionService
	rdb            *redis.Client
}

func NewOrderExecutor(
	orderRepo repository.OrderRepository,
	positionRepo repository.PositionRepository,
	ledger LedgerClient,
	priceFeed PriceFeedClient,
	symbolInfo SymbolInfoProvider,
	feeCalc *fees.FeeCalculator,
	publisher events.OrderEventPublisher,
	updatePub *OrderUpdatePublisher,
	positionSvc *PositionService,
	rdb *redis.Client,
) *OrderExecutor {
	return &OrderExecutor{
		orderRepo: orderRepo, positionRepo: positionRepo,
		ledger: ledger, priceFeed: priceFeed,
		symbolInfo: symbolInfo, feeCalc: feeCalc,
		publisher: publisher, updatePub: updatePub,
		positionSvc: positionSvc, rdb: rdb,
	}
}

// ExecuteOrder processes a new order: validate → price → lock → fill → ledger → publish.
func (ex *OrderExecutor) ExecuteOrder(ctx context.Context, order *domain.Order) (*domain.OrderFill, error) {
	// ── Step 0: Idempotency by ClientOrderID ──────────────────────────

	if order.ClientOrderID != "" {
		existing, err := ex.orderRepo.GetOrderByClientID(ctx, order.ClientOrderID)
		if err == nil && existing != nil {
			return nil, &domain.OrderError{Code: domain.ErrCodeDuplicateClientID, Message: "duplicate client_order_id"}
		}
	}

	// ── Step 1: Get symbol info ───────────────────────────────────────

	info, err := ex.symbolInfo.GetSymbolInfo(ctx, order.Symbol)
	if err != nil || info == nil {
		return nil, &domain.OrderError{Code: domain.ErrCodeInvalidSymbol, Message: "unknown symbol"}
	}

	// ── Step 2: Get current price ─────────────────────────────────────

	tick, err := ex.priceFeed.GetTick(ctx, order.Symbol)
	if err != nil {
		return nil, &domain.OrderError{Code: domain.ErrCodeStalePriceData, Message: "price feed unavailable"}
	}
	if time.Since(tick.Timestamp) > priceStaleness {
		return nil, &domain.OrderError{Code: domain.ErrCodeStalePriceData, Message: "price data stale"}
	}

	// ── Step 3: Determine fill price ──────────────────────────────────

	fillPrice, shouldQueue := ex.determineFillPrice(order, tick)
	if shouldQueue {
		// Limit/stop order that cannot be filled immediately — accept and queue.
		return ex.acceptAndQueueOrder(ctx, order, tick)
	}

	// ── Step 4: Validate price ────────────────────────────────────────

	if order.OrderType == domain.OrderTypeLimit {
		if err := validation.ValidatePrice(*order.Price, tick.MidPrice, *info); err != nil {
			return ex.rejectOrder(ctx, order, err.Error())
		}
	}

	// ── Step 5: Validate order ────────────────────────────────────────

	order.FillPrice = fillPrice

	if err := ex.validateOrder(ctx, order, info); err != nil {
		return ex.rejectOrder(ctx, order, err.Error())
	}

	// ── Step 6: Lock user balance ─────────────────────────────────────

	lockCurrency := info.QuoteAsset
	if order.Side == domain.SideSell && order.MarketType == domain.MarketTypeSpot {
		lockCurrency = info.BaseAsset
	}
	lockKey := fmt.Sprintf(balanceLockKey, order.UserID.String(), lockCurrency)

	acquired, err := ex.acquireLock(ctx, lockKey)
	if err != nil || !acquired {
		return nil, &domain.OrderError{Code: domain.ErrCodeBalanceLockFailed, Message: "concurrent order in progress"}
	}
	defer ex.releaseLock(ctx, lockKey)

	// ── Step 7: Re-verify balance under lock ──────────────────────────

	if err := ex.recheckBalance(ctx, order, info); err != nil {
		return ex.rejectOrder(ctx, order, err.Error())
	}

	// ── Step 8: Calculate fee ─────────────────────────────────────────

	volume30d := decimal.Zero // TODO: fetch from volume tracking service
	feeRate := ex.feeCalc.GetFeeRate(volume30d, order.MarketType)
	feeAmount, feeCurrency := ex.feeCalc.CalculateFee(
		order.Quantity, fillPrice, feeRate,
		order.Side, order.MarketType,
		info.BaseAsset, info.QuoteAsset,
	)

	order.Fee = feeAmount
	order.FeeCurrency = feeCurrency

	// ── Step 9: Create fill ───────────────────────────────────────────

	fill := &domain.OrderFill{
		ID:          uuid.New(),
		OrderID:     order.ID,
		UserID:      order.UserID,
		Symbol:      order.Symbol,
		Side:        order.Side,
		Quantity:    order.Quantity,
		Price:       fillPrice,
		Fee:         feeAmount,
		FeeCurrency: feeCurrency,
		CreatedAt:   time.Now().UTC(),
	}

	// ── Step 10: Call ledger service ──────────────────────────────────

	ledgerRef := fmt.Sprintf("fill:%s", fill.ID.String())
	txnID, err := ex.ledger.ProcessTradeFill(ctx, TradeFillRequest{
		ReferenceID: ledgerRef,
		UserID:      order.UserID.String(),
		Symbol:      order.Symbol,
		Side:        string(order.Side),
		MarketType:  string(order.MarketType),
		Quantity:    order.Quantity,
		Price:       fillPrice,
		Fee:         feeAmount,
		FeeCurrency: feeCurrency,
		BaseAsset:   info.BaseAsset,
		QuoteAsset:  info.QuoteAsset,
	})
	if err != nil {
		return nil, &domain.OrderError{Code: domain.ErrCodeLedgerFailed, Message: "ledger service call failed"}
	}

	fill.LedgerTransactionID = txnID
	order.LedgerTransactionID = &txnID

	// ── Step 11: Persist fill + update order atomically ───────────────

	now := time.Now().UTC()
	order.FilledQuantity = order.Quantity
	order.AverageFillPrice = fillPrice
	order.FillPrice = fillPrice
	order.FilledAt = &now

	if err := statemachine.Transition(order, domain.OrderStatusAccepted, ""); err != nil {
		return nil, err
	}
	if err := statemachine.Transition(order, domain.OrderStatusFilled, ""); err != nil {
		return nil, err
	}

	if err := ex.orderRepo.CreateOrder(ctx, order); err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}
	if err := ex.orderRepo.CreateOrderFill(ctx, fill); err != nil {
		return nil, fmt.Errorf("create fill: %w", err)
	}

	// ── Step 12: Update position (futures only) ──────────────────────

	if order.MarketType == domain.MarketTypeFutures {
		marginType := domain.MarginTypeIsolated
		if order.MarginType != nil {
			marginType = *order.MarginType
		}
		risk, _ := ex.symbolInfo.GetRiskParameters(ctx, order.Symbol)
		if risk != nil {
			_ = ex.positionSvc.UpdatePosition(ctx, *fill, order.Leverage, marginType, *risk)
		}
	}

	// ── Step 13: Publish events ──────────────────────────────────────

	_ = ex.publisher.PublishOrderFilled(ctx, events.OrderFilled{
		OrderID:    order.ID.String(),
		UserID:     order.UserID.String(),
		Symbol:     order.Symbol,
		Side:       string(order.Side),
		Quantity:   order.Quantity,
		FillPrice:  fillPrice,
		Fee:        feeAmount,
		MarketType: string(order.MarketType),
		Timestamp:  now,
	})

	ex.updatePub.PublishOrderUpdate(order.UserID.String(), "order.filled", order)

	return fill, nil
}

// CancelOrder cancels a pending/accepted order.
func (ex *OrderExecutor) CancelOrder(ctx context.Context, orderID, userID string) error {
	oid, _ := uuid.Parse(orderID)
	order, err := ex.orderRepo.GetOrderByID(ctx, oid)
	if err != nil {
		return &domain.OrderError{Code: domain.ErrCodeOrderNotFound, Message: "order not found"}
	}
	if order.UserID.String() != userID {
		return &domain.OrderError{Code: domain.ErrCodeOrderNotFound, Message: "order not found"}
	}

	if !statemachine.CanTransition(order.Status, domain.OrderStatusCancelled) {
		return &domain.OrderError{Code: domain.ErrCodeOrderNotCancellable, Message: "order cannot be cancelled"}
	}

	if err := statemachine.Transition(order, domain.OrderStatusCancelled, "user cancelled"); err != nil {
		return err
	}

	if err := ex.orderRepo.UpdateOrder(ctx, order); err != nil {
		return fmt.Errorf("update order: %w", err)
	}

	// Remove from pending set if applicable.
	if order.OrderType == domain.OrderTypeLimit || order.OrderType == domain.OrderTypeStopLimit {
		pendingKey := fmt.Sprintf("pending:%s:%s", order.Side, order.Symbol)
		ex.rdb.ZRem(ctx, pendingKey, order.ID.String())
	}

	_ = ex.publisher.PublishOrderCancelled(ctx, events.OrderCancelled{
		OrderID: order.ID.String(), UserID: order.UserID.String(),
		Symbol: order.Symbol, Timestamp: time.Now().UTC(),
	})

	ex.updatePub.PublishOrderUpdate(order.UserID.String(), "order.cancelled", order)

	return nil
}

// ───────────────────────────────────────────────────────────────────────────
// Internals
// ───────────────────────────────────────────────────────────────────────────

func (ex *OrderExecutor) determineFillPrice(order *domain.Order, tick *domain.PriceTick) (decimal.Decimal, bool) {
	switch order.OrderType {
	case domain.OrderTypeMarket:
		if order.Side == domain.SideBuy {
			return tick.AskPrice, false // fill at best ask
		}
		return tick.BidPrice, false // fill at best bid

	case domain.OrderTypeLimit:
		if order.Side == domain.SideBuy && order.Price.GreaterThanOrEqual(tick.AskPrice) {
			return tick.AskPrice, false
		}
		if order.Side == domain.SideSell && order.Price.LessThanOrEqual(tick.BidPrice) {
			return tick.BidPrice, false
		}
		return decimal.Zero, true // queue

	case domain.OrderTypeStopLimit, domain.OrderTypeTakeProfit:
		return decimal.Zero, true // always queue until trigger

	default:
		return tick.MidPrice, false
	}
}

func (ex *OrderExecutor) acceptAndQueueOrder(ctx context.Context, order *domain.Order, tick *domain.PriceTick) (*domain.OrderFill, error) {
	order.ID = uuid.New()

	if err := statemachine.Transition(order, domain.OrderStatusAccepted, ""); err != nil {
		return nil, err
	}

	if err := ex.orderRepo.CreateOrder(ctx, order); err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}

	// Add to Redis sorted set for pending order processor.
	var score float64
	if order.Price != nil {
		score, _ = order.Price.Float64()
	}
	pendingKey := fmt.Sprintf("pending:%s:%s", order.Side, order.Symbol)
	ex.rdb.ZAdd(ctx, pendingKey, redis.Z{Score: score, Member: order.ID.String()})

	_ = ex.publisher.PublishOrderCreated(ctx, events.OrderCreated{
		OrderID: order.ID.String(), UserID: order.UserID.String(),
		Symbol: order.Symbol, Side: string(order.Side),
		OrderType: string(order.OrderType), Quantity: order.Quantity,
		Price: order.Price, Timestamp: time.Now().UTC(),
	})

	ex.updatePub.PublishOrderUpdate(order.UserID.String(), "order.accepted", order)

	return nil, nil // no fill yet
}

func (ex *OrderExecutor) rejectOrder(ctx context.Context, order *domain.Order, reason string) (*domain.OrderFill, error) {
	order.ID = uuid.New()
	_ = statemachine.Transition(order, domain.OrderStatusRejected, reason)
	_ = ex.orderRepo.CreateOrder(ctx, order) // persist rejected order for audit
	ex.updatePub.PublishOrderUpdate(order.UserID.String(), "order.rejected", order)
	return nil, &domain.OrderError{Code: domain.ErrCodeInsufficientBalance, Message: reason}
}

func (ex *OrderExecutor) validateOrder(ctx context.Context, order *domain.Order, info *domain.SymbolInfo) error {
	if order.MarketType == domain.MarketTypeSpot {
		balance, err := ex.getUserBalance(ctx, order, info)
		if err != nil {
			return err
		}
		return validation.ValidateSpotOrder(order, balance, *info)
	}

	// Futures
	margin, err := ex.ledger.GetUserFuturesMargin(ctx, order.UserID.String(), info.QuoteAsset)
	if err != nil {
		return fmt.Errorf("get margin: %w", err)
	}
	risk, err := ex.symbolInfo.GetRiskParameters(ctx, order.Symbol)
	if err != nil {
		return fmt.Errorf("get risk params: %w", err)
	}

	existingQty := decimal.Zero
	pos, _ := ex.positionRepo.GetPosition(ctx, order.UserID, order.Symbol)
	if pos != nil {
		existingQty = pos.Quantity
	}

	return validation.ValidateFuturesOrder(order, margin, *info, *risk, existingQty)
}

func (ex *OrderExecutor) getUserBalance(ctx context.Context, order *domain.Order, info *domain.SymbolInfo) (decimal.Decimal, error) {
	currency := info.QuoteAsset
	if order.Side == domain.SideSell {
		currency = info.BaseAsset
	}
	return ex.ledger.GetUserBalance(ctx, order.UserID.String(), currency)
}

func (ex *OrderExecutor) recheckBalance(ctx context.Context, order *domain.Order, info *domain.SymbolInfo) error {
	if order.MarketType == domain.MarketTypeSpot {
		balance, err := ex.getUserBalance(ctx, order, info)
		if err != nil {
			return err
		}
		return validation.ValidateSpotOrder(order, balance, *info)
	}
	return nil // futures margin already checked
}

func (ex *OrderExecutor) acquireLock(ctx context.Context, key string) (bool, error) {
	ok, err := ex.rdb.SetNX(ctx, key, "1", balanceLockTTL).Result()
	return ok, err
}

func (ex *OrderExecutor) releaseLock(ctx context.Context, key string) {
	ex.rdb.Del(ctx, key)
}
