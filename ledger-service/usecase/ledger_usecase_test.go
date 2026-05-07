package usecase_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"vcoins/ledger-service/domain"
	"vcoins/ledger-service/events"
	"vcoins/ledger-service/repository"
	"vcoins/ledger-service/usecase"
)

// ═══════════════════════════════════════════════════════════════════════════
// Mock Repository
// ═══════════════════════════════════════════════════════════════════════════

type mockLedgerRepo struct {
	mu           sync.Mutex
	accounts     map[uuid.UUID]*domain.LedgerAccount
	transactions map[string]*domain.LedgerTransaction // keyed by reference_id
	entries      []domain.LedgerEntry
	lastHash     string
}

func newMockRepo() *mockLedgerRepo {
	return &mockLedgerRepo{
		accounts:     make(map[uuid.UUID]*domain.LedgerAccount),
		transactions: make(map[string]*domain.LedgerTransaction),
	}
}

func (m *mockLedgerRepo) CreateAccount(_ context.Context, acct *domain.LedgerAccount) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if acct.ID == uuid.Nil {
		acct.ID = uuid.New()
	}
	m.accounts[acct.ID] = acct
	return nil
}

func (m *mockLedgerRepo) GetAccount(_ context.Context, id uuid.UUID) (*domain.LedgerAccount, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.accounts[id]
	if !ok {
		return nil, repository.ErrAccountNotFound
	}
	return a, nil
}

func (m *mockLedgerRepo) GetAccountByUserAndType(_ context.Context, userID uuid.UUID, at domain.AccountType, currency string) (*domain.LedgerAccount, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, a := range m.accounts {
		if a.UserID != nil && *a.UserID == userID && a.AccountType == at && a.Currency == currency {
			return a, nil
		}
	}
	return nil, repository.ErrAccountNotFound
}

func (m *mockLedgerRepo) GetOrCreateAccount(_ context.Context, userID *uuid.UUID, at domain.AccountType, currency string) (*domain.LedgerAccount, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	// Look for existing.
	for _, a := range m.accounts {
		uidMatch := (a.UserID == nil && userID == nil) ||
			(a.UserID != nil && userID != nil && *a.UserID == *userID)
		if uidMatch && a.AccountType == at && a.Currency == currency {
			return a, nil
		}
	}
	// Create new.
	acct := &domain.LedgerAccount{
		ID:          uuid.New(),
		UserID:      userID,
		AccountType: at,
		Currency:    currency,
		IsActive:    true,
	}
	m.accounts[acct.ID] = acct
	return acct, nil
}

func (m *mockLedgerRepo) CreateTransaction(_ context.Context, tx *domain.LedgerTransaction) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Idempotency.
	if existing, ok := m.transactions[tx.ReferenceID]; ok {
		*tx = *existing
		return nil
	}

	// Balance check.
	totalDebits := decimal.Zero
	totalCredits := decimal.Zero
	for _, e := range tx.Entries {
		switch e.Direction {
		case domain.DirectionDebit:
			totalDebits = totalDebits.Add(e.Amount)
		case domain.DirectionCredit:
			totalCredits = totalCredits.Add(e.Amount)
		}
	}
	if !totalDebits.Equal(totalCredits) {
		return fmt.Errorf("%w: debits=%s credits=%s",
			repository.ErrUnbalancedEntries, totalDebits.StringFixed(8), totalCredits.StringFixed(8))
	}

	// Negative balance check.
	for _, e := range tx.Entries {
		if e.Direction != domain.DirectionDebit {
			continue
		}
		bal := m.balanceOf(e.AccountID, e.Currency)
		if bal.Sub(e.Amount).LessThan(decimal.Zero) {
			return fmt.Errorf("%w: account %s has %s, need %s",
				repository.ErrInsufficientBalance, e.AccountID, bal.StringFixed(8), e.Amount.StringFixed(8))
		}
	}

	tx.ID = uuid.New()
	for i := range tx.Entries {
		tx.Entries[i].ID = uuid.New()
		tx.Entries[i].TransactionID = tx.ID
	}
	m.entries = append(m.entries, tx.Entries...)
	m.transactions[tx.ReferenceID] = tx
	return nil
}

func (m *mockLedgerRepo) balanceOf(accountID uuid.UUID, currency string) decimal.Decimal {
	bal := decimal.Zero
	for _, e := range m.entries {
		if e.AccountID == accountID && e.Currency == currency {
			if e.Direction == domain.DirectionCredit {
				bal = bal.Add(e.Amount)
			} else {
				bal = bal.Sub(e.Amount)
			}
		}
	}
	return bal
}

func (m *mockLedgerRepo) GetTransaction(_ context.Context, id uuid.UUID) (*domain.LedgerTransaction, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, tx := range m.transactions {
		if tx.ID == id {
			return tx, nil
		}
	}
	return nil, repository.ErrTransactionNotFound
}

func (m *mockLedgerRepo) GetTransactionByReference(_ context.Context, refID string) (*domain.LedgerTransaction, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	tx, ok := m.transactions[refID]
	if !ok {
		return nil, repository.ErrTransactionNotFound
	}
	return tx, nil
}

func (m *mockLedgerRepo) GetBalance(_ context.Context, accountID uuid.UUID, currency string) (decimal.Decimal, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.balanceOf(accountID, currency), nil
}

func (m *mockLedgerRepo) GetUserBalance(_ context.Context, userID uuid.UUID, currency string) (decimal.Decimal, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	bal := decimal.Zero
	for _, a := range m.accounts {
		if a.UserID != nil && *a.UserID == userID &&
			(a.AccountType == domain.AccountTypeUserSpot || a.AccountType == domain.AccountTypeUserFuturesMargin) {
			bal = bal.Add(m.balanceOf(a.ID, currency))
		}
	}
	return bal, nil
}

func (m *mockLedgerRepo) GetAccountBalance(_ context.Context, userID *uuid.UUID, at domain.AccountType, currency string) (decimal.Decimal, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, a := range m.accounts {
		uidMatch := (a.UserID == nil && userID == nil) ||
			(a.UserID != nil && userID != nil && *a.UserID == *userID)
		if uidMatch && a.AccountType == at && a.Currency == currency {
			return m.balanceOf(a.ID, currency), nil
		}
	}
	return decimal.Zero, nil
}

func (m *mockLedgerRepo) GetLastTransactionHash(_ context.Context) (string, error) {
	return m.lastHash, nil
}

func (m *mockLedgerRepo) CreateSnapshot(_ context.Context, _ *domain.BalanceSnapshot) error {
	return nil
}

func (m *mockLedgerRepo) GetTotalDebitsAndCredits(_ context.Context) (decimal.Decimal, decimal.Decimal, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, c := decimal.Zero, decimal.Zero
	for _, e := range m.entries {
		if e.Direction == domain.DirectionDebit {
			d = d.Add(e.Amount)
		} else {
			c = c.Add(e.Amount)
		}
	}
	return d, c, nil
}

func (m *mockLedgerRepo) GetUnbalancedTransactions(_ context.Context) ([]uuid.UUID, error) {
	return nil, nil
}

// ═══════════════════════════════════════════════════════════════════════════
// Helper: seed user with a deposit first
// ═══════════════════════════════════════════════════════════════════════════

func seedDeposit(t *testing.T, uc usecase.LedgerUseCase, userID uuid.UUID, currency string, amount decimal.Decimal) {
	t.Helper()
	_, err := uc.ProcessDeposit(context.Background(), usecase.DepositRequest{
		UserID:      userID,
		Currency:    currency,
		Amount:      amount,
		ReferenceID: "deposit-" + uuid.New().String(),
	})
	if err != nil {
		t.Fatalf("seed deposit failed: %v", err)
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// Tests
// ═══════════════════════════════════════════════════════════════════════════

func TestProcessTradeFill_BuySuccess(t *testing.T) {
	repo := newMockRepo()
	pub := events.NewNoopPublisher()
	uc := usecase.NewLedgerUseCase(repo, pub)
	userID := uuid.New()

	// Seed: user has 10,000 USDT.
	seedDeposit(t, uc, userID, "USDT", decimal.NewFromInt(10000))

	// BUY 0.1 BTC @ 65,000 USDT, 0.1% fee = 6.5 USDT.
	tx, err := uc.ProcessTradeFill(context.Background(), usecase.TradeFillRequest{
		UserID:      userID,
		Symbol:      "BTCUSDT",
		Side:        "buy",
		Quantity:    decimal.NewFromFloat(0.1),
		Price:       decimal.NewFromInt(65000),
		Fee:         decimal.NewFromFloat(6.5),
		FeeAsset:    "USDT",
		ReferenceID: "trade-buy-001",
	})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if tx == nil {
		t.Fatal("expected non-nil transaction")
	}

	// Verify: 6 entries created.
	if len(tx.Entries) != 6 {
		t.Fatalf("expected 6 entries, got %d", len(tx.Entries))
	}

	// Verify debits == credits across all entries.
	totalD, totalC := decimal.Zero, decimal.Zero
	for _, e := range tx.Entries {
		if e.Direction == domain.DirectionDebit {
			totalD = totalD.Add(e.Amount)
		} else {
			totalC = totalC.Add(e.Amount)
		}
	}
	if !totalD.Equal(totalC) {
		t.Fatalf("unbalanced: debits=%s credits=%s", totalD.StringFixed(8), totalC.StringFixed(8))
	}

	// Verify user USDT balance: 10000 - 6500 - 6.5 = 3493.5
	usdtBal, _ := repo.GetAccountBalance(context.Background(), &userID, domain.AccountTypeUserSpot, "USDT")
	expected := decimal.NewFromFloat(3493.5)
	if !usdtBal.Equal(expected) {
		t.Fatalf("expected USDT balance %s, got %s", expected.StringFixed(8), usdtBal.StringFixed(8))
	}

	// Verify user BTC balance: 0.1
	btcBal, _ := repo.GetAccountBalance(context.Background(), &userID, domain.AccountTypeUserSpot, "BTC")
	if !btcBal.Equal(decimal.NewFromFloat(0.1)) {
		t.Fatalf("expected BTC balance 0.1, got %s", btcBal.StringFixed(8))
	}
}

func TestProcessTradeFill_SellSuccess(t *testing.T) {
	repo := newMockRepo()
	pub := events.NewNoopPublisher()
	uc := usecase.NewLedgerUseCase(repo, pub)
	userID := uuid.New()

	// Seed: user has 1 BTC and 100 USDT (for fees).
	seedDeposit(t, uc, userID, "BTC", decimal.NewFromInt(1))
	seedDeposit(t, uc, userID, "USDT", decimal.NewFromInt(100))

	// SELL 0.1 BTC @ 65,000 USDT, 0.1% fee = 6.5 USDT.
	tx, err := uc.ProcessTradeFill(context.Background(), usecase.TradeFillRequest{
		UserID:      userID,
		Symbol:      "BTCUSDT",
		Side:        "sell",
		Quantity:    decimal.NewFromFloat(0.1),
		Price:       decimal.NewFromInt(65000),
		Fee:         decimal.NewFromFloat(6.5),
		FeeAsset:    "USDT",
		ReferenceID: "trade-sell-001",
	})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(tx.Entries) != 6 {
		t.Fatalf("expected 6 entries, got %d", len(tx.Entries))
	}

	// User BTC should be 0.9
	btcBal, _ := repo.GetAccountBalance(context.Background(), &userID, domain.AccountTypeUserSpot, "BTC")
	if !btcBal.Equal(decimal.NewFromFloat(0.9)) {
		t.Fatalf("expected BTC 0.9, got %s", btcBal.StringFixed(8))
	}

	// User USDT should be 100 + 6500 - 6.5 = 6593.5
	usdtBal, _ := repo.GetAccountBalance(context.Background(), &userID, domain.AccountTypeUserSpot, "USDT")
	expected := decimal.NewFromFloat(6593.5)
	if !usdtBal.Equal(expected) {
		t.Fatalf("expected USDT %s, got %s", expected.StringFixed(8), usdtBal.StringFixed(8))
	}
}

func TestProcessTradeFill_InsufficientBalance(t *testing.T) {
	repo := newMockRepo()
	pub := events.NewNoopPublisher()
	uc := usecase.NewLedgerUseCase(repo, pub)
	userID := uuid.New()

	// Seed: user has only 100 USDT — not enough for 0.1 BTC @ 65,000.
	seedDeposit(t, uc, userID, "USDT", decimal.NewFromInt(100))

	_, err := uc.ProcessTradeFill(context.Background(), usecase.TradeFillRequest{
		UserID:      userID,
		Symbol:      "BTCUSDT",
		Side:        "buy",
		Quantity:    decimal.NewFromFloat(0.1),
		Price:       decimal.NewFromInt(65000),
		Fee:         decimal.NewFromFloat(6.5),
		FeeAsset:    "USDT",
		ReferenceID: "trade-insufficient-001",
	})
	if err == nil {
		t.Fatal("expected insufficient balance error, got nil")
	}
	if !errors.Is(err, repository.ErrInsufficientBalance) {
		// Check unwrapped message.
		if !containsStr(err.Error(), "insufficient") {
			t.Fatalf("expected insufficient balance error, got: %v", err)
		}
	}
}

func TestProcessTradeFill_DuplicateReferenceID(t *testing.T) {
	repo := newMockRepo()
	pub := events.NewNoopPublisher()
	uc := usecase.NewLedgerUseCase(repo, pub)
	userID := uuid.New()

	seedDeposit(t, uc, userID, "USDT", decimal.NewFromInt(20000))

	req := usecase.TradeFillRequest{
		UserID:      userID,
		Symbol:      "BTCUSDT",
		Side:        "buy",
		Quantity:    decimal.NewFromFloat(0.1),
		Price:       decimal.NewFromInt(65000),
		Fee:         decimal.NewFromFloat(6.5),
		FeeAsset:    "USDT",
		ReferenceID: "trade-idempotent-001",
	}

	// First call succeeds.
	tx1, err := uc.ProcessTradeFill(context.Background(), req)
	if err != nil {
		t.Fatalf("first call failed: %v", err)
	}

	// Second call with same referenceID should return same transaction (idempotent).
	tx2, err := uc.ProcessTradeFill(context.Background(), req)
	if err != nil {
		t.Fatalf("second call failed: %v", err)
	}
	if tx1.ID != tx2.ID {
		t.Fatalf("idempotency broken: tx1.ID=%s tx2.ID=%s", tx1.ID, tx2.ID)
	}

	// Verify balance was only affected once.
	usdtBal, _ := repo.GetAccountBalance(context.Background(), &userID, domain.AccountTypeUserSpot, "USDT")
	expected := decimal.NewFromFloat(13493.5) // 20000 - 6500 - 6.5
	if !usdtBal.Equal(expected) {
		t.Fatalf("expected USDT %s after idempotent calls, got %s", expected.StringFixed(8), usdtBal.StringFixed(8))
	}
}

func TestProcessTradeFill_UnbalancedEntriesShouldFail(t *testing.T) {
	// This test directly uses the mock repo to verify that unbalanced entries
	// are rejected at the repository level.
	repo := newMockRepo()

	tx := &domain.LedgerTransaction{
		ReferenceID:     "unbalanced-001",
		TransactionType: domain.TransactionTypeTradeFill,
		Description:     "intentionally unbalanced",
		Entries: []domain.LedgerEntry{
			{AccountID: uuid.New(), Direction: domain.DirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USDT"},
			{AccountID: uuid.New(), Direction: domain.DirectionCredit, Amount: decimal.NewFromInt(50), Currency: "USDT"},
		},
	}

	err := repo.CreateTransaction(context.Background(), tx)
	if err == nil {
		t.Fatal("expected error for unbalanced entries, got nil")
	}
	if !containsStr(err.Error(), "debits") {
		t.Fatalf("expected unbalanced error message, got: %v", err)
	}
}

func TestProcessDeposit_Success(t *testing.T) {
	repo := newMockRepo()
	pub := events.NewNoopPublisher()
	uc := usecase.NewLedgerUseCase(repo, pub)
	userID := uuid.New()

	tx, err := uc.ProcessDeposit(context.Background(), usecase.DepositRequest{
		UserID:      userID,
		Currency:    "USDT",
		Amount:      decimal.NewFromInt(5000),
		ReferenceID: "deposit-001",
	})
	if err != nil {
		t.Fatalf("deposit failed: %v", err)
	}
	if len(tx.Entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(tx.Entries))
	}

	bal, _ := repo.GetAccountBalance(context.Background(), &userID, domain.AccountTypeUserSpot, "USDT")
	if !bal.Equal(decimal.NewFromInt(5000)) {
		t.Fatalf("expected balance 5000, got %s", bal.StringFixed(8))
	}
}

func TestProcessWithdrawal_InsufficientBalance(t *testing.T) {
	repo := newMockRepo()
	pub := events.NewNoopPublisher()
	uc := usecase.NewLedgerUseCase(repo, pub)
	userID := uuid.New()

	seedDeposit(t, uc, userID, "USDT", decimal.NewFromInt(100))

	_, err := uc.ProcessWithdrawal(context.Background(), usecase.WithdrawalRequest{
		UserID:      userID,
		Currency:    "USDT",
		Amount:      decimal.NewFromInt(200),
		Fee:         decimal.NewFromInt(1),
		ReferenceID: "withdraw-insufficient-001",
	})
	if err == nil {
		t.Fatal("expected insufficient balance error")
	}
}

func TestReconciliation_Balanced(t *testing.T) {
	repo := newMockRepo()
	pub := events.NewNoopPublisher()
	ledgerUC := usecase.NewLedgerUseCase(repo, pub)
	balUC := usecase.NewBalanceUseCase(repo)
	userID := uuid.New()

	// Run several operations.
	seedDeposit(t, ledgerUC, userID, "USDT", decimal.NewFromInt(50000))

	_, err := ledgerUC.ProcessTradeFill(context.Background(), usecase.TradeFillRequest{
		UserID:      userID,
		Symbol:      "BTCUSDT",
		Side:        "buy",
		Quantity:    decimal.NewFromFloat(0.5),
		Price:       decimal.NewFromInt(60000),
		Fee:         decimal.NewFromFloat(30),
		FeeAsset:    "USDT",
		ReferenceID: "trade-recon-001",
	})
	if err != nil {
		t.Fatalf("trade fill failed: %v", err)
	}

	report, err := balUC.RunReconciliation(context.Background())
	if err != nil {
		t.Fatalf("reconciliation failed: %v", err)
	}
	if !report.IsBalanced {
		t.Fatalf("expected balanced ledger, got discrepancy: %s", report.DiscrepancyAmount.StringFixed(8))
	}
}

// containsStr is a simple substring check helper.
func containsStr(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(s) > 0 && contains(s, sub))
}

func contains(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
