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

type MarginType string

const (
	MarginTypeIsolated MarginType = "isolated"
	MarginTypeCross    MarginType = "cross"
)

type PositionSide string

const (
	PositionSideLong  PositionSide = "long"
	PositionSideShort PositionSide = "short"
)

type PositionStatus string

const (
	PositionStatusOpen       PositionStatus = "open"
	PositionStatusClosed     PositionStatus = "closed"
	PositionStatusLiquidated PositionStatus = "liquidated"
)

type FundDirection string

const (
	FundDirectionCredit FundDirection = "credit"
	FundDirectionDebit  FundDirection = "debit"
)

type FundSourceType string

const (
	FundSourceLiquidationFee FundSourceType = "liquidation_fee"
	FundSourceNegativeEquity FundSourceType = "negative_equity"
	FundSourceAdminAdjust    FundSourceType = "admin_adjustment"
)

// ═══════════════════════════════════════════════════════════════════════════
// Risk Parameters
// ═══════════════════════════════════════════════════════════════════════════

type RiskParameters struct {
	ID                    uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Symbol                string          `gorm:"type:varchar(32);not null;uniqueIndex:idx_risk_symbol_market" json:"symbol"`
	MarketType            MarketType      `gorm:"type:varchar(16);not null;uniqueIndex:idx_risk_symbol_market" json:"market_type"`
	MaxLeverage           int             `gorm:"not null;default:125" json:"max_leverage"`
	MaintenanceMarginRate decimal.Decimal `gorm:"type:numeric(10,6);not null" json:"maintenance_margin_rate"`
	InitialMarginRate     decimal.Decimal `gorm:"type:numeric(10,6);not null" json:"initial_margin_rate"`
	LiquidationFeeRate    decimal.Decimal `gorm:"type:numeric(10,6);not null" json:"liquidation_fee_rate"`
	MaxPositionSize       decimal.Decimal `gorm:"type:numeric(28,8);not null" json:"max_position_size"`
	IsActive              bool            `gorm:"not null;default:true" json:"is_active"`
	UpdatedBy             *string         `gorm:"type:varchar(128)" json:"updated_by,omitempty"`
	CreatedAt             time.Time       `gorm:"not null;default:now()" json:"created_at"`
	UpdatedAt             time.Time       `gorm:"not null;default:now()" json:"updated_at"`
}

func (RiskParameters) TableName() string { return "risk_parameters" }

// ═══════════════════════════════════════════════════════════════════════════
// Position (read from order-service, cached in memory)
// ═══════════════════════════════════════════════════════════════════════════

type Position struct {
	ID                uuid.UUID       `json:"id"`
	UserID            uuid.UUID       `json:"user_id"`
	Symbol            string          `json:"symbol"`
	Side              PositionSide    `json:"side"`
	MarginType        MarginType      `json:"margin_type"`
	Leverage          int             `json:"leverage"`
	EntryPrice        decimal.Decimal `json:"entry_price"`
	Quantity          decimal.Decimal `json:"quantity"`
	Margin            decimal.Decimal `json:"margin"`
	UnrealizedPnL     decimal.Decimal `json:"unrealized_pnl"`
	RealizedPnL       decimal.Decimal `json:"realized_pnl"`
	LiquidationPrice  decimal.Decimal `json:"liquidation_price"`
	MaintenanceMargin decimal.Decimal `json:"maintenance_margin"`
	Status            PositionStatus  `json:"status"`
	OpenedAt          time.Time       `json:"opened_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

// ═══════════════════════════════════════════════════════════════════════════
// Margin Info (computed in real-time)
// ═══════════════════════════════════════════════════════════════════════════

type MarginInfo struct {
	UserID            uuid.UUID       `json:"user_id"`
	Symbol            string          `json:"symbol"`
	MarginType        MarginType      `json:"margin_type"`
	Leverage          int             `json:"leverage"`
	PositionValue     decimal.Decimal `json:"position_value"`
	InitialMargin     decimal.Decimal `json:"initial_margin"`
	MaintenanceMargin decimal.Decimal `json:"maintenance_margin"`
	MarginBalance     decimal.Decimal `json:"margin_balance"`
	UnrealizedPnL     decimal.Decimal `json:"unrealized_pnl"`
	MarginRatio       decimal.Decimal `json:"margin_ratio"`
	LiquidationPrice  decimal.Decimal `json:"liquidation_price"`
	BankruptcyPrice   decimal.Decimal `json:"bankruptcy_price"`
	IsAtRisk          bool            `json:"is_at_risk"`
	IsMarginCall      bool            `json:"is_margin_call"`
	IsLiquidatable    bool            `json:"is_liquidatable"`
}

// ═══════════════════════════════════════════════════════════════════════════
// Liquidation Record
// ═══════════════════════════════════════════════════════════════════════════

type LiquidationRecord struct {
	ID                        uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	PositionID                uuid.UUID       `gorm:"type:uuid;not null;index:idx_liq_position_id" json:"position_id"`
	UserID                    uuid.UUID       `gorm:"type:uuid;not null;index:idx_liq_user_id" json:"user_id"`
	Symbol                    string          `gorm:"type:varchar(32);not null" json:"symbol"`
	Side                      PositionSide    `gorm:"type:varchar(8);not null" json:"side"`
	Quantity                  decimal.Decimal `gorm:"type:numeric(28,8);not null" json:"quantity"`
	EntryPrice                decimal.Decimal `gorm:"type:numeric(28,8);not null" json:"entry_price"`
	LiquidationPrice          decimal.Decimal `gorm:"type:numeric(28,8);not null" json:"liquidation_price"`
	BankruptcyPrice           decimal.Decimal `gorm:"type:numeric(28,8);not null" json:"bankruptcy_price"`
	LossAmount                decimal.Decimal `gorm:"type:numeric(28,8);not null" json:"loss_amount"`
	InsuranceFundContribution decimal.Decimal `gorm:"type:numeric(28,8);not null;default:0" json:"insurance_fund_contribution"`
	LedgerTransactionID       string          `gorm:"type:varchar(128)" json:"ledger_transaction_id"`
	CreatedAt                 time.Time       `gorm:"not null;default:now()" json:"created_at"`
}

func (LiquidationRecord) TableName() string { return "liquidation_records" }

// LiquidationStats for admin dashboards.
type LiquidationStats struct {
	TotalLiquidations    int64           `json:"total_liquidations"`
	TotalLossAmount      decimal.Decimal `json:"total_loss_amount"`
	TotalInsuranceUsed   decimal.Decimal `json:"total_insurance_used"`
	AvgLiquidationSize   decimal.Decimal `json:"avg_liquidation_size"`
}

// ═══════════════════════════════════════════════════════════════════════════
// ADL Record
// ═══════════════════════════════════════════════════════════════════════════

type ADLRecord struct {
	ID                      uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	LiquidatedPositionID    uuid.UUID       `gorm:"type:uuid;not null" json:"liquidated_position_id"`
	CounterpartyPositionID  uuid.UUID       `gorm:"type:uuid;not null" json:"counterparty_position_id"`
	Symbol                  string          `gorm:"type:varchar(32);not null" json:"symbol"`
	Side                    PositionSide    `gorm:"type:varchar(8);not null" json:"side"`
	Quantity                decimal.Decimal `gorm:"type:numeric(28,8);not null" json:"quantity"`
	ADLPrice                decimal.Decimal `gorm:"type:numeric(28,8);not null" json:"adl_price"`
	CreatedAt               time.Time       `gorm:"not null;default:now()" json:"created_at"`
}

func (ADLRecord) TableName() string { return "adl_records" }

type ADLRankedPosition struct {
	Position       Position        `json:"position"`
	ProfitRatio    decimal.Decimal `json:"profit_ratio"`
	LeverageRatio  decimal.Decimal `json:"leverage_ratio"`
	ADLScore       decimal.Decimal `json:"adl_score"`
	Rank           int             `json:"rank"`
}

// ═══════════════════════════════════════════════════════════════════════════
// Insurance Fund
// ═══════════════════════════════════════════════════════════════════════════

type InsuranceFundEntry struct {
	ID                  uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Currency            string          `gorm:"type:varchar(16);not null;index:idx_insurance_currency" json:"currency"`
	Amount              decimal.Decimal `gorm:"type:numeric(28,8);not null" json:"amount"`
	Direction           FundDirection   `gorm:"type:varchar(8);not null" json:"direction"`
	SourceType          FundSourceType  `gorm:"type:varchar(32);not null" json:"source_type"`
	SourceID            string          `gorm:"type:varchar(128)" json:"source_id"`
	LedgerTransactionID string          `gorm:"type:varchar(128)" json:"ledger_transaction_id"`
	CreatedAt           time.Time       `gorm:"not null;default:now()" json:"created_at"`
}

func (InsuranceFundEntry) TableName() string { return "insurance_fund_history" }

type InsuranceFundBalance struct {
	Currency string          `gorm:"type:varchar(16);primaryKey" json:"currency"`
	Balance  decimal.Decimal `gorm:"type:numeric(28,8);not null;default:0" json:"balance"`
}

func (InsuranceFundBalance) TableName() string { return "insurance_fund_balances" }

type InsuranceFundStats struct {
	Balances             []InsuranceFundBalance `json:"balances"`
	LiquidationFees30d   decimal.Decimal        `json:"liquidation_fees_30d"`
	NegativeEquity30d    decimal.Decimal        `json:"negative_equity_30d"`
	FundUtilizationRate  decimal.Decimal        `json:"fund_utilization_rate"`
}

// ═══════════════════════════════════════════════════════════════════════════
// Funding Fee
// ═══════════════════════════════════════════════════════════════════════════

type FundingFeeRecord struct {
	ID         uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID     uuid.UUID       `gorm:"type:uuid;not null;index:idx_funding_user_id" json:"user_id"`
	PositionID uuid.UUID       `gorm:"type:uuid;not null" json:"position_id"`
	Symbol     string          `gorm:"type:varchar(32);not null" json:"symbol"`
	Side       PositionSide    `gorm:"type:varchar(8);not null" json:"side"`
	Quantity   decimal.Decimal `gorm:"type:numeric(28,8);not null" json:"quantity"`
	MarkPrice  decimal.Decimal `gorm:"type:numeric(28,8);not null" json:"mark_price"`
	FundingRate decimal.Decimal `gorm:"type:numeric(18,10);not null" json:"funding_rate"`
	FeeAmount  decimal.Decimal `gorm:"type:numeric(28,8);not null" json:"fee_amount"`
	Direction  FundDirection   `gorm:"type:varchar(8);not null" json:"direction"` // credit or debit
	CreatedAt  time.Time       `gorm:"not null;default:now()" json:"created_at"`
}

func (FundingFeeRecord) TableName() string { return "funding_fee_history" }

// ═══════════════════════════════════════════════════════════════════════════
// Error Codes
// ═══════════════════════════════════════════════════════════════════════════

type RiskError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *RiskError) Error() string { return e.Message }

const (
	ErrCodePositionNotFound    = "POSITION_NOT_FOUND"
	ErrCodeAlreadyLiquidated   = "ALREADY_LIQUIDATED"
	ErrCodeNotLiquidatable     = "NOT_LIQUIDATABLE"
	ErrCodeLockFailed          = "LOCK_FAILED"
	ErrCodeLedgerFailed        = "LEDGER_FAILED"
	ErrCodeInsufficientFund    = "INSUFFICIENT_INSURANCE_FUND"
	ErrCodeInvalidRiskParam    = "INVALID_RISK_PARAMETER"
	ErrCodeInternalError       = "INTERNAL_ERROR"
)
