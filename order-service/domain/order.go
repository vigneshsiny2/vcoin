package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// ═══════════════════════════════════════════════════════════════════════════
// Enums
// ═══════════════════════════════════════════════════════════════════════════

type MarketType string

const (
	MarketTypeSpot    MarketType = "spot"
	MarketTypeFutures MarketType = "futures"
)

type OrderType string

const (
	OrderTypeMarket    OrderType = "market"
	OrderTypeLimit     OrderType = "limit"
	OrderTypeStopLimit OrderType = "stop_limit"
	OrderTypeTakeProfit OrderType = "take_profit"
)

type Side string

const (
	SideBuy  Side = "buy"
	SideSell Side = "sell"
)

type OrderStatus string

const (
	OrderStatusPending          OrderStatus = "pending"
	OrderStatusAccepted         OrderStatus = "accepted"
	OrderStatusFilled           OrderStatus = "filled"
	OrderStatusPartiallyFilled  OrderStatus = "partially_filled"
	OrderStatusCancelled        OrderStatus = "cancelled"
	OrderStatusRejected         OrderStatus = "rejected"
	OrderStatusExpired          OrderStatus = "expired"
)

// ═══════════════════════════════════════════════════════════════════════════
// Order
// ═══════════════════════════════════════════════════════════════════════════

type Order struct {
	ID                  uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID              uuid.UUID       `gorm:"type:uuid;not null;index:idx_orders_user_id" json:"user_id"`
	Symbol              string          `gorm:"type:varchar(32);not null;index:idx_orders_symbol" json:"symbol"`
	MarketType          MarketType      `gorm:"type:varchar(16);not null" json:"market_type"`
	OrderType           OrderType       `gorm:"type:varchar(24);not null" json:"order_type"`
	Side                Side            `gorm:"type:varchar(8);not null" json:"side"`
	Quantity            decimal.Decimal `gorm:"type:numeric(28,8);not null" json:"quantity"`
	Price               *decimal.Decimal `gorm:"type:numeric(28,8)" json:"price,omitempty"`
	StopPrice           *decimal.Decimal `gorm:"type:numeric(28,8)" json:"stop_price,omitempty"`
	FilledQuantity      decimal.Decimal `gorm:"type:numeric(28,8);not null;default:0" json:"filled_quantity"`
	AverageFillPrice    decimal.Decimal `gorm:"type:numeric(28,8);not null;default:0" json:"average_fill_price"`
	Status              OrderStatus     `gorm:"type:varchar(24);not null;default:'pending';index:idx_orders_status" json:"status"`
	Fee                 decimal.Decimal `gorm:"type:numeric(28,8);not null;default:0" json:"fee"`
	FeeCurrency         string          `gorm:"type:varchar(16)" json:"fee_currency,omitempty"`
	FillPrice           decimal.Decimal `gorm:"type:numeric(28,8);not null;default:0" json:"fill_price"`
	LedgerTransactionID *string         `gorm:"type:varchar(128)" json:"ledger_transaction_id,omitempty"`
	ClientOrderID       string          `gorm:"type:varchar(128);uniqueIndex:idx_orders_client_id" json:"client_order_id"`
	RejectReason        *string         `gorm:"type:text" json:"reject_reason,omitempty"`
	Leverage            int             `gorm:"not null;default:1" json:"leverage"`
	MarginType          *MarginType     `gorm:"type:varchar(16)" json:"margin_type,omitempty"`
	CreatedAt           time.Time       `gorm:"not null;default:now()" json:"created_at"`
	UpdatedAt           time.Time       `gorm:"not null;default:now()" json:"updated_at"`
	FilledAt            *time.Time      `gorm:"" json:"filled_at,omitempty"`
}

func (Order) TableName() string { return "orders" }

// ═══════════════════════════════════════════════════════════════════════════
// OrderFill
// ═══════════════════════════════════════════════════════════════════════════

type OrderFill struct {
	ID                  uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	OrderID             uuid.UUID       `gorm:"type:uuid;not null;index:idx_fills_order_id" json:"order_id"`
	UserID              uuid.UUID       `gorm:"type:uuid;not null;index:idx_fills_user_id" json:"user_id"`
	Symbol              string          `gorm:"type:varchar(32);not null" json:"symbol"`
	Side                Side            `gorm:"type:varchar(8);not null" json:"side"`
	Quantity            decimal.Decimal `gorm:"type:numeric(28,8);not null" json:"quantity"`
	Price               decimal.Decimal `gorm:"type:numeric(28,8);not null" json:"price"`
	Fee                 decimal.Decimal `gorm:"type:numeric(28,8);not null" json:"fee"`
	FeeCurrency         string          `gorm:"type:varchar(16);not null" json:"fee_currency"`
	LedgerTransactionID string          `gorm:"type:varchar(128);not null" json:"ledger_transaction_id"`
	CreatedAt           time.Time       `gorm:"not null;default:now()" json:"created_at"`
}

func (OrderFill) TableName() string { return "order_fills" }

// ═══════════════════════════════════════════════════════════════════════════
// Supporting Types
// ═══════════════════════════════════════════════════════════════════════════

type MarginType string

const (
	MarginTypeIsolated MarginType = "isolated"
	MarginTypeCross    MarginType = "cross"
)

// SymbolInfo carries exchange-info style filters for a trading pair.
type SymbolInfo struct {
	Symbol          string          `json:"symbol"`
	BaseAsset       string          `json:"base_asset"`
	QuoteAsset      string          `json:"quote_asset"`
	MinQty          decimal.Decimal `json:"min_qty"`
	MaxQty          decimal.Decimal `json:"max_qty"`
	StepSize        decimal.Decimal `json:"step_size"`
	TickSize        decimal.Decimal `json:"tick_size"`
	MinNotional     decimal.Decimal `json:"min_notional"`
	MaxPriceDeviation decimal.Decimal `json:"max_price_deviation"` // fraction, e.g. 0.10 = 10%
	IsTrading       bool            `json:"is_trading"`
}

// OrderFilters for querying orders.
type OrderFilters struct {
	Symbol     string      `form:"symbol"`
	Status     OrderStatus `form:"status"`
	MarketType MarketType  `form:"market_type"`
	StartTime  *time.Time  `form:"start_time"`
	EndTime    *time.Time  `form:"end_time"`
	Limit      int         `form:"limit"`
	Offset     int         `form:"offset"`
}

// PlaceOrderRequest is the inbound DTO for order creation.
type PlaceOrderRequest struct {
	Symbol        string          `json:"symbol"         binding:"required"`
	MarketType    MarketType      `json:"market_type"    binding:"required"`
	OrderType     OrderType       `json:"order_type"     binding:"required"`
	Side          Side            `json:"side"           binding:"required"`
	Quantity      decimal.Decimal `json:"quantity"       binding:"required"`
	Price         *decimal.Decimal `json:"price"`
	StopPrice     *decimal.Decimal `json:"stop_price"`
	Leverage      int             `json:"leverage"`
	MarginType    *MarginType     `json:"margin_type"`
	ClientOrderID string          `json:"client_order_id" binding:"required"`
}

// ClosePositionRequest is the inbound DTO for closing a futures position.
type ClosePositionRequest struct {
	Quantity *decimal.Decimal `json:"quantity"` // nil = close entire position
}

// PriceTick is a snapshot from the price feed.
type PriceTick struct {
	Symbol    string          `json:"symbol"`
	BidPrice  decimal.Decimal `json:"bid_price"`
	AskPrice  decimal.Decimal `json:"ask_price"`
	MidPrice  decimal.Decimal `json:"mid_price"`
	Timestamp time.Time       `json:"timestamp"`
}

// RiskParameters are platform-wide or per-symbol risk controls for futures.
type RiskParameters struct {
	Symbol               string          `json:"symbol"`
	MaxLeverage          int             `json:"max_leverage"`
	MaxPositionSizeUSDT  decimal.Decimal `json:"max_position_size_usdt"`
	MaintenanceMarginRate decimal.Decimal `json:"maintenance_margin_rate"` // e.g. 0.005 = 0.5%
}

// OrderError carries a structured error code.
type OrderError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *OrderError) Error() string { return e.Message }

// Sentinel error codes.
const (
	ErrCodeInvalidSymbol         = "INVALID_SYMBOL"
	ErrCodeInvalidQuantity       = "INVALID_QUANTITY"
	ErrCodeInvalidPrice          = "INVALID_PRICE"
	ErrCodeInsufficientBalance   = "INSUFFICIENT_BALANCE"
	ErrCodeInsufficientMargin    = "INSUFFICIENT_MARGIN"
	ErrCodeExceedsMaxLeverage    = "EXCEEDS_MAX_LEVERAGE"
	ErrCodeExceedsMaxPosition    = "EXCEEDS_MAX_POSITION"
	ErrCodeStalePriceData        = "STALE_PRICE_DATA"
	ErrCodeOrderNotFound         = "ORDER_NOT_FOUND"
	ErrCodePositionNotFound      = "POSITION_NOT_FOUND"
	ErrCodeInvalidTransition     = "INVALID_STATE_TRANSITION"
	ErrCodeDuplicateClientID     = "DUPLICATE_CLIENT_ORDER_ID"
	ErrCodeLedgerFailed          = "LEDGER_SERVICE_FAILED"
	ErrCodeBalanceLockFailed     = "BALANCE_LOCK_FAILED"
	ErrCodeOrderNotCancellable   = "ORDER_NOT_CANCELLABLE"
	ErrCodeInternalError         = "INTERNAL_ERROR"
)
