package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// ---------------------------------------------------------------------------
// Account Types
// ---------------------------------------------------------------------------

type AccountType string

const (
	AccountTypeUserSpot          AccountType = "user_spot"
	AccountTypeUserFuturesMargin AccountType = "user_futures_margin"
	AccountTypeHouseSpot         AccountType = "house_spot"
	AccountTypeHouseFutures      AccountType = "house_futures"
	AccountTypeFeeRevenue        AccountType = "fee_revenue"
	AccountTypeInsuranceFund     AccountType = "insurance_fund"
	AccountTypeBinanceHedge      AccountType = "binance_hedge"
)

func (a AccountType) IsValid() bool {
	switch a {
	case AccountTypeUserSpot, AccountTypeUserFuturesMargin,
		AccountTypeHouseSpot, AccountTypeHouseFutures,
		AccountTypeFeeRevenue, AccountTypeInsuranceFund,
		AccountTypeBinanceHedge:
		return true
	}
	return false
}

// IsSystemAccount returns true if the account type belongs to the house / system.
func (a AccountType) IsSystemAccount() bool {
	switch a {
	case AccountTypeHouseSpot, AccountTypeHouseFutures,
		AccountTypeFeeRevenue, AccountTypeInsuranceFund,
		AccountTypeBinanceHedge:
		return true
	}
	return false
}

// ---------------------------------------------------------------------------
// Transaction Types
// ---------------------------------------------------------------------------

type TransactionType string

const (
	TransactionTypeTradeFill       TransactionType = "trade_fill"
	TransactionTypeFee             TransactionType = "fee"
	TransactionTypeDeposit         TransactionType = "deposit"
	TransactionTypeWithdrawal      TransactionType = "withdrawal"
	TransactionTypeLiquidation     TransactionType = "liquidation"
	TransactionTypeFundingFee      TransactionType = "funding_fee"
	TransactionTypeHedgeSettlement TransactionType = "hedge_settlement"
	TransactionTypeAdminAdjustment TransactionType = "admin_adjustment"
)

func (t TransactionType) IsValid() bool {
	switch t {
	case TransactionTypeTradeFill, TransactionTypeFee,
		TransactionTypeDeposit, TransactionTypeWithdrawal,
		TransactionTypeLiquidation, TransactionTypeFundingFee,
		TransactionTypeHedgeSettlement, TransactionTypeAdminAdjustment:
		return true
	}
	return false
}

// ---------------------------------------------------------------------------
// Entry Direction
// ---------------------------------------------------------------------------

type Direction string

const (
	DirectionDebit  Direction = "debit"
	DirectionCredit Direction = "credit"
)

// ---------------------------------------------------------------------------
// Funding Fee Direction (pay or receive)
// ---------------------------------------------------------------------------

type FundingDirection string

const (
	FundingDirectionPay     FundingDirection = "pay"
	FundingDirectionReceive FundingDirection = "receive"
)

// ---------------------------------------------------------------------------
// Domain Structs
// ---------------------------------------------------------------------------

// LedgerAccount represents a single account in the double-entry ledger.
// System accounts (house, fee_revenue, insurance_fund) have UserID == nil.
type LedgerAccount struct {
	ID          uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID      *uuid.UUID  `gorm:"type:uuid;index"                                json:"user_id"`
	AccountType AccountType `gorm:"type:varchar(32);not null"                      json:"account_type"`
	Currency    string      `gorm:"type:varchar(16);not null"                      json:"currency"`
	IsActive    bool        `gorm:"not null;default:true"                          json:"is_active"`
	CreatedAt   time.Time   `gorm:"not null;default:now()"                         json:"created_at"`
}

func (LedgerAccount) TableName() string { return "ledger_accounts" }

// LedgerTransaction is an immutable, hash-chained record grouping a set of
// balanced debit/credit entries into one atomic operation.
type LedgerTransaction struct {
	ID              uuid.UUID              `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ReferenceID     string                 `gorm:"type:varchar(128);uniqueIndex;not null"         json:"reference_id"`
	TransactionType TransactionType        `gorm:"type:varchar(32);not null"                      json:"transaction_type"`
	Description     string                 `gorm:"type:text;not null"                             json:"description"`
	PreviousHash    *string                `gorm:"type:char(64)"                                  json:"previous_hash"`
	CurrentHash     string                 `gorm:"type:char(64);not null"                         json:"current_hash"`
	Metadata        map[string]interface{} `gorm:"type:jsonb;default:'{}'"                        json:"metadata"`
	CreatedAt       time.Time              `gorm:"not null;default:now()"                         json:"created_at"`

	// Entries loaded eagerly; never persisted as a GORM column.
	Entries []LedgerEntry `gorm:"foreignKey:TransactionID" json:"entries"`
}

func (LedgerTransaction) TableName() string { return "ledger_transactions" }

// LedgerEntry is one leg of a double-entry ledger transaction.
// Amount is always > 0; sign is carried by Direction.
type LedgerEntry struct {
	ID            uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TransactionID uuid.UUID       `gorm:"type:uuid;not null;index"                       json:"transaction_id"`
	AccountID     uuid.UUID       `gorm:"type:uuid;not null;index"                       json:"account_id"`
	Direction     Direction       `gorm:"type:varchar(8);not null"                       json:"direction"`
	Amount        decimal.Decimal `gorm:"type:numeric(28,8);not null"                    json:"amount"`
	Currency      string          `gorm:"type:varchar(16);not null"                      json:"currency"`
	CreatedAt     time.Time       `gorm:"not null;default:now()"                         json:"created_at"`
}

func (LedgerEntry) TableName() string { return "ledger_entries" }

// BalanceSnapshot captures a point-in-time balance for an account,
// taken immediately after a specific transaction.
type BalanceSnapshot struct {
	ID            uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	AccountID     uuid.UUID       `gorm:"type:uuid;not null;index"                       json:"account_id"`
	Currency      string          `gorm:"type:varchar(16);not null"                      json:"currency"`
	Balance       decimal.Decimal `gorm:"type:numeric(28,8);not null"                    json:"balance"`
	TransactionID uuid.UUID       `gorm:"type:uuid;not null"                             json:"transaction_id"`
	SnapshotAt    time.Time       `gorm:"not null;default:now()"                         json:"snapshot_at"`
}

func (BalanceSnapshot) TableName() string { return "balance_snapshots" }

// ---------------------------------------------------------------------------
// Reconciliation Report
// ---------------------------------------------------------------------------

type ReconciliationReport struct {
	TotalDebits         decimal.Decimal   `json:"total_debits"`
	TotalCredits        decimal.Decimal   `json:"total_credits"`
	IsBalanced          bool              `json:"is_balanced"`
	DiscrepancyAmount   decimal.Decimal   `json:"discrepancy_amount"`
	DiscrepancyAccounts []uuid.UUID       `json:"discrepancy_accounts,omitempty"`
	CheckedAt           time.Time         `json:"checked_at"`
}
