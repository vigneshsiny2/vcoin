package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"vcoins/ledger-service/domain"
	"vcoins/ledger-service/repository"
)

// BalanceUseCase provides read‐only balance queries and reconciliation.
type BalanceUseCase interface {
	GetUserSpotBalance(ctx context.Context, userID uuid.UUID, currency string) (decimal.Decimal, error)
	GetUserFuturesMargin(ctx context.Context, userID uuid.UUID, currency string) (decimal.Decimal, error)
	GetHouseExposure(ctx context.Context, currency string) (decimal.Decimal, error)
	GetInsuranceFundBalance(ctx context.Context, currency string) (decimal.Decimal, error)
	RunReconciliation(ctx context.Context) (*domain.ReconciliationReport, error)
}

type balanceUseCaseImpl struct {
	repo repository.LedgerRepository
}

func NewBalanceUseCase(repo repository.LedgerRepository) BalanceUseCase {
	return &balanceUseCaseImpl{repo: repo}
}

func (uc *balanceUseCaseImpl) GetUserSpotBalance(ctx context.Context, userID uuid.UUID, currency string) (decimal.Decimal, error) {
	bal, err := uc.repo.GetAccountBalance(ctx, &userID, domain.AccountTypeUserSpot, currency)
	if err != nil {
		return decimal.Zero, fmt.Errorf("get user spot balance: %w", err)
	}
	return bal, nil
}

func (uc *balanceUseCaseImpl) GetUserFuturesMargin(ctx context.Context, userID uuid.UUID, currency string) (decimal.Decimal, error) {
	bal, err := uc.repo.GetAccountBalance(ctx, &userID, domain.AccountTypeUserFuturesMargin, currency)
	if err != nil {
		return decimal.Zero, fmt.Errorf("get user futures margin: %w", err)
	}
	return bal, nil
}

func (uc *balanceUseCaseImpl) GetHouseExposure(ctx context.Context, currency string) (decimal.Decimal, error) {
	spotBal, err := uc.repo.GetAccountBalance(ctx, nil, domain.AccountTypeHouseSpot, currency)
	if err != nil {
		return decimal.Zero, fmt.Errorf("get house spot balance: %w", err)
	}
	futuresBal, err := uc.repo.GetAccountBalance(ctx, nil, domain.AccountTypeHouseFutures, currency)
	if err != nil {
		return decimal.Zero, fmt.Errorf("get house futures balance: %w", err)
	}
	return spotBal.Add(futuresBal), nil
}

func (uc *balanceUseCaseImpl) GetInsuranceFundBalance(ctx context.Context, currency string) (decimal.Decimal, error) {
	bal, err := uc.repo.GetAccountBalance(ctx, nil, domain.AccountTypeInsuranceFund, currency)
	if err != nil {
		return decimal.Zero, fmt.Errorf("get insurance fund balance: %w", err)
	}
	return bal, nil
}

func (uc *balanceUseCaseImpl) RunReconciliation(ctx context.Context) (*domain.ReconciliationReport, error) {
	totalDebits, totalCredits, err := uc.repo.GetTotalDebitsAndCredits(ctx)
	if err != nil {
		return nil, fmt.Errorf("get totals: %w", err)
	}

	discrepancy := totalDebits.Sub(totalCredits)
	isBalanced := discrepancy.IsZero()

	report := &domain.ReconciliationReport{
		TotalDebits:       totalDebits,
		TotalCredits:      totalCredits,
		IsBalanced:        isBalanced,
		DiscrepancyAmount: discrepancy,
		CheckedAt:         time.Now().UTC(),
	}

	if !isBalanced {
		ids, err := uc.repo.GetUnbalancedTransactions(ctx)
		if err != nil {
			return nil, fmt.Errorf("get unbalanced transactions: %w", err)
		}
		report.DiscrepancyAccounts = ids
	}

	return report, nil
}
