package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"vcoins/ledger-service/domain"
	"vcoins/ledger-service/internal/hashchain"
)

// Sentinel errors returned by the repository layer.
var (
	ErrAccountNotFound     = errors.New("ledger account not found")
	ErrTransactionNotFound = errors.New("ledger transaction not found")
	ErrUnbalancedEntries   = errors.New("sum of debits does not equal sum of credits")
	ErrInsufficientBalance = errors.New("insufficient account balance")
	ErrNoEntries           = errors.New("transaction must have at least two entries")
)

// ledgerRepoImpl implements LedgerRepository backed by PostgreSQL via GORM.
type ledgerRepoImpl struct {
	db *gorm.DB
}

// NewLedgerRepository returns a production repository instance.
func NewLedgerRepository(db *gorm.DB) LedgerRepository {
	return &ledgerRepoImpl{db: db}
}

// ───────────────────────────────────────────────────────────────────────────
// Account operations
// ───────────────────────────────────────────────────────────────────────────

func (r *ledgerRepoImpl) CreateAccount(ctx context.Context, account *domain.LedgerAccount) error {
	if account.ID == uuid.Nil {
		account.ID = uuid.New()
	}
	account.CreatedAt = time.Now().UTC()
	return r.db.WithContext(ctx).Create(account).Error
}

func (r *ledgerRepoImpl) GetAccount(ctx context.Context, id uuid.UUID) (*domain.LedgerAccount, error) {
	var acct domain.LedgerAccount
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&acct).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrAccountNotFound
	}
	return &acct, err
}

func (r *ledgerRepoImpl) GetAccountByUserAndType(
	ctx context.Context,
	userID uuid.UUID,
	accountType domain.AccountType,
	currency string,
) (*domain.LedgerAccount, error) {
	var acct domain.LedgerAccount
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND account_type = ? AND currency = ?", userID, accountType, currency).
		First(&acct).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrAccountNotFound
	}
	return &acct, err
}

func (r *ledgerRepoImpl) GetOrCreateAccount(
	ctx context.Context,
	userID *uuid.UUID,
	accountType domain.AccountType,
	currency string,
) (*domain.LedgerAccount, error) {
	acct := domain.LedgerAccount{
		ID:          uuid.New(),
		UserID:      userID,
		AccountType: accountType,
		Currency:    currency,
		IsActive:    true,
		CreatedAt:   time.Now().UTC(),
	}

	// ON CONFLICT DO NOTHING + return the existing row.
	result := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}, {Name: "account_type"}, {Name: "currency"}},
			DoNothing: true,
		}).
		Create(&acct)

	if result.Error != nil {
		return nil, result.Error
	}

	// If the row was not inserted (conflict), fetch the existing one.
	if result.RowsAffected == 0 {
		var existing domain.LedgerAccount
		q := r.db.WithContext(ctx).Where("account_type = ? AND currency = ?", accountType, currency)
		if userID != nil {
			q = q.Where("user_id = ?", *userID)
		} else {
			q = q.Where("user_id IS NULL")
		}
		if err := q.First(&existing).Error; err != nil {
			return nil, fmt.Errorf("fetch existing account: %w", err)
		}
		return &existing, nil
	}

	return &acct, nil
}

// ───────────────────────────────────────────────────────────────────────────
// Transaction operations
// ───────────────────────────────────────────────────────────────────────────

func (r *ledgerRepoImpl) CreateTransaction(ctx context.Context, tx *domain.LedgerTransaction) error {
	if len(tx.Entries) < 2 {
		return ErrNoEntries
	}

	// 1. Verify sum(debits) == sum(credits).
	totalDebits := decimal.Zero
	totalCredits := decimal.Zero
	for _, e := range tx.Entries {
		if e.Amount.LessThanOrEqual(decimal.Zero) {
			return fmt.Errorf("entry amount must be positive, got %s", e.Amount.String())
		}
		switch e.Direction {
		case domain.DirectionDebit:
			totalDebits = totalDebits.Add(e.Amount)
		case domain.DirectionCredit:
			totalCredits = totalCredits.Add(e.Amount)
		default:
			return fmt.Errorf("invalid entry direction: %s", e.Direction)
		}
	}
	if !totalDebits.Equal(totalCredits) {
		return fmt.Errorf("%w: debits=%s credits=%s", ErrUnbalancedEntries, totalDebits.StringFixed(8), totalCredits.StringFixed(8))
	}

	// 2. Execute everything inside a serialisable DB transaction.
	return r.db.WithContext(ctx).Transaction(func(dbTx *gorm.DB) error {
		// 2a. Idempotency check: if ReferenceID already exists, populate tx and return nil.
		var existing domain.LedgerTransaction
		err := dbTx.Where("reference_id = ?", tx.ReferenceID).First(&existing).Error
		if err == nil {
			// Already processed — load entries and fill caller's struct.
			var entries []domain.LedgerEntry
			if err := dbTx.Where("transaction_id = ?", existing.ID).Find(&entries).Error; err != nil {
				return fmt.Errorf("load existing entries: %w", err)
			}
			existing.Entries = entries
			*tx = existing
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("idempotency check: %w", err)
		}

		// 2b. Balance-go-negative check: for every debit entry, verify the
		//     account has sufficient funds.
		for _, e := range tx.Entries {
			if e.Direction != domain.DirectionDebit {
				continue
			}
			currentBalance, err := r.getBalanceInTx(dbTx, e.AccountID, e.Currency)
			if err != nil {
				return fmt.Errorf("balance check for account %s: %w", e.AccountID, err)
			}
			if currentBalance.Sub(e.Amount).LessThan(decimal.Zero) {
				return fmt.Errorf("%w: account %s has %s %s, need %s",
					ErrInsufficientBalance, e.AccountID, currentBalance.StringFixed(8), e.Currency, e.Amount.StringFixed(8))
			}
		}

		// 2c. Hash chain: fetch previous hash and compute current.
		var lastHash *string
		var lastTx domain.LedgerTransaction
		err = dbTx.Order("created_at DESC").First(&lastTx).Error
		if err == nil {
			lastHash = &lastTx.CurrentHash
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("fetch last tx hash: %w", err)
		}
		tx.PreviousHash = lastHash

		if tx.ID == uuid.Nil {
			tx.ID = uuid.New()
		}
		tx.CreatedAt = time.Now().UTC()
		tx.CurrentHash = hashchain.ComputeTransactionHash(tx)

		// 2d. Insert the transaction row.
		if err := dbTx.Omit("Entries").Create(tx).Error; err != nil {
			return fmt.Errorf("insert transaction: %w", err)
		}

		// 2e. Insert all entries.
		for i := range tx.Entries {
			tx.Entries[i].ID = uuid.New()
			tx.Entries[i].TransactionID = tx.ID
			tx.Entries[i].CreatedAt = tx.CreatedAt
		}
		if err := dbTx.Create(&tx.Entries).Error; err != nil {
			return fmt.Errorf("insert entries: %w", err)
		}

		return nil
	})
}

func (r *ledgerRepoImpl) GetTransaction(ctx context.Context, id uuid.UUID) (*domain.LedgerTransaction, error) {
	var tx domain.LedgerTransaction
	err := r.db.WithContext(ctx).Preload("Entries").Where("id = ?", id).First(&tx).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrTransactionNotFound
	}
	return &tx, err
}

func (r *ledgerRepoImpl) GetTransactionByReference(ctx context.Context, referenceID string) (*domain.LedgerTransaction, error) {
	var tx domain.LedgerTransaction
	err := r.db.WithContext(ctx).Preload("Entries").Where("reference_id = ?", referenceID).First(&tx).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrTransactionNotFound
	}
	return &tx, err
}

// ───────────────────────────────────────────────────────────────────────────
// Balance queries
// ───────────────────────────────────────────────────────────────────────────

// getBalanceInTx derives balance within an active DB transaction (for balance checks).
func (r *ledgerRepoImpl) getBalanceInTx(dbTx *gorm.DB, accountID uuid.UUID, currency string) (decimal.Decimal, error) {
	var result struct {
		Balance decimal.Decimal
	}
	err := dbTx.Raw(`
		SELECT COALESCE(
			SUM(CASE direction WHEN 'credit' THEN amount WHEN 'debit' THEN -amount END),
			0
		) AS balance
		FROM ledger_entries
		WHERE account_id = ? AND currency = ?
	`, accountID, currency).Scan(&result).Error
	return result.Balance, err
}

func (r *ledgerRepoImpl) GetBalance(ctx context.Context, accountID uuid.UUID, currency string) (decimal.Decimal, error) {
	return r.getBalanceInTx(r.db.WithContext(ctx), accountID, currency)
}

func (r *ledgerRepoImpl) GetUserBalance(ctx context.Context, userID uuid.UUID, currency string) (decimal.Decimal, error) {
	var result struct {
		Balance decimal.Decimal
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(
			SUM(CASE le.direction WHEN 'credit' THEN le.amount WHEN 'debit' THEN -le.amount END),
			0
		) AS balance
		FROM ledger_entries le
		JOIN ledger_accounts la ON la.id = le.account_id
		WHERE la.user_id = ?
		  AND le.currency = ?
		  AND la.account_type IN ('user_spot', 'user_futures_margin')
	`, userID, currency).Scan(&result).Error
	return result.Balance, err
}

func (r *ledgerRepoImpl) GetAccountBalance(
	ctx context.Context,
	userID *uuid.UUID,
	accountType domain.AccountType,
	currency string,
) (decimal.Decimal, error) {
	var result struct {
		Balance decimal.Decimal
	}
	query := `
		SELECT COALESCE(
			SUM(CASE le.direction WHEN 'credit' THEN le.amount WHEN 'debit' THEN -le.amount END),
			0
		) AS balance
		FROM ledger_entries le
		JOIN ledger_accounts la ON la.id = le.account_id
		WHERE la.account_type = ?
		  AND le.currency = ?
	`
	var err error
	if userID != nil {
		query += " AND la.user_id = ?"
		err = r.db.WithContext(ctx).Raw(query, accountType, currency, *userID).Scan(&result).Error
	} else {
		query += " AND la.user_id IS NULL"
		err = r.db.WithContext(ctx).Raw(query, accountType, currency).Scan(&result).Error
	}
	return result.Balance, err
}

// ───────────────────────────────────────────────────────────────────────────
// Hash chain
// ───────────────────────────────────────────────────────────────────────────

func (r *ledgerRepoImpl) GetLastTransactionHash(ctx context.Context) (string, error) {
	var tx domain.LedgerTransaction
	err := r.db.WithContext(ctx).Order("created_at DESC").First(&tx).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return tx.CurrentHash, nil
}

// ───────────────────────────────────────────────────────────────────────────
// Snapshots
// ───────────────────────────────────────────────────────────────────────────

func (r *ledgerRepoImpl) CreateSnapshot(ctx context.Context, snapshot *domain.BalanceSnapshot) error {
	if snapshot.ID == uuid.Nil {
		snapshot.ID = uuid.New()
	}
	snapshot.SnapshotAt = time.Now().UTC()
	return r.db.WithContext(ctx).Create(snapshot).Error
}

// ───────────────────────────────────────────────────────────────────────────
// Reconciliation
// ───────────────────────────────────────────────────────────────────────────

func (r *ledgerRepoImpl) GetTotalDebitsAndCredits(ctx context.Context) (debits, credits decimal.Decimal, err error) {
	var result struct {
		TotalDebits  decimal.Decimal
		TotalCredits decimal.Decimal
	}
	err = r.db.WithContext(ctx).Raw(`
		SELECT
			COALESCE(SUM(CASE direction WHEN 'debit'  THEN amount ELSE 0 END), 0) AS total_debits,
			COALESCE(SUM(CASE direction WHEN 'credit' THEN amount ELSE 0 END), 0) AS total_credits
		FROM ledger_entries
	`).Scan(&result).Error
	return result.TotalDebits, result.TotalCredits, err
}

func (r *ledgerRepoImpl) GetUnbalancedTransactions(ctx context.Context) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := r.db.WithContext(ctx).Raw(`
		SELECT le.transaction_id
		FROM ledger_entries le
		GROUP BY le.transaction_id
		HAVING
			SUM(CASE direction WHEN 'debit'  THEN amount ELSE 0 END) <>
			SUM(CASE direction WHEN 'credit' THEN amount ELSE 0 END)
	`).Scan(&ids).Error
	return ids, err
}
