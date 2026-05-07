package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"vcoins/ledger-service/domain"
)

// LedgerRepository defines the data‑access contract for the double‑entry ledger.
// Every implementation must guarantee:
//   - Balances are always derived from ledger_entries (no stored balance column).
//   - CreateTransaction inserts the transaction + all entries in a single DB transaction.
//   - Idempotency: duplicate ReferenceIDs return the existing transaction, never re-process.
type LedgerRepository interface {
	// ── Account operations ──────────────────────────────────────────────────

	// CreateAccount inserts a new ledger account.
	CreateAccount(ctx context.Context, account *domain.LedgerAccount) error

	// GetAccount returns the account for the given ID or ErrAccountNotFound.
	GetAccount(ctx context.Context, id uuid.UUID) (*domain.LedgerAccount, error)

	// GetAccountByUserAndType looks up the account matching the (userID, accountType, currency) triple.
	GetAccountByUserAndType(ctx context.Context, userID uuid.UUID, accountType domain.AccountType, currency string) (*domain.LedgerAccount, error)

	// GetOrCreateAccount atomically fetches or creates the account
	// for the given (userID, accountType, currency) triple.
	GetOrCreateAccount(ctx context.Context, userID *uuid.UUID, accountType domain.AccountType, currency string) (*domain.LedgerAccount, error)

	// ── Transaction operations ──────────────────────────────────────────────

	// CreateTransaction atomically persists a ledger transaction with all its
	// entries. It verifies sum(debits)==sum(credits) and enforces idempotency via
	// the ReferenceID. If a transaction with the same ReferenceID already exists,
	// the existing one is returned with no error.
	CreateTransaction(ctx context.Context, tx *domain.LedgerTransaction) error

	// GetTransaction returns the transaction by ID, including its entries.
	GetTransaction(ctx context.Context, id uuid.UUID) (*domain.LedgerTransaction, error)

	// GetTransactionByReference returns the transaction matching the idempotency key.
	GetTransactionByReference(ctx context.Context, referenceID string) (*domain.LedgerTransaction, error)

	// ── Balance queries ─────────────────────────────────────────────────────

	// GetBalance derives the current balance for a specific account and currency
	// by summing all ledger entries (credits - debits).
	GetBalance(ctx context.Context, accountID uuid.UUID, currency string) (decimal.Decimal, error)

	// GetUserBalance derives the aggregate balance for a user across all accounts
	// of the given currency (user_spot + user_futures_margin).
	GetUserBalance(ctx context.Context, userID uuid.UUID, currency string) (decimal.Decimal, error)

	// GetAccountBalance derives balance for a specific account type.
	GetAccountBalance(ctx context.Context, userID *uuid.UUID, accountType domain.AccountType, currency string) (decimal.Decimal, error)

	// ── Hash chain ──────────────────────────────────────────────────────────

	// GetLastTransactionHash returns the current_hash of the most recent
	// ledger transaction, or "" if the ledger is empty.
	GetLastTransactionHash(ctx context.Context) (string, error)

	// ── Snapshots ───────────────────────────────────────────────────────────

	// CreateSnapshot persists a point-in-time balance snapshot.
	CreateSnapshot(ctx context.Context, snapshot *domain.BalanceSnapshot) error

	// ── Reconciliation ──────────────────────────────────────────────────────

	// GetTotalDebitsAndCredits returns the global sum of all debits and credits.
	GetTotalDebitsAndCredits(ctx context.Context) (debits, credits decimal.Decimal, err error)

	// GetUnbalancedTransactions returns IDs of transactions whose entries do not balance.
	GetUnbalancedTransactions(ctx context.Context) ([]uuid.UUID, error)
}
