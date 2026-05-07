package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"

	"vcoins/risk-engine/domain"
	"vcoins/risk-engine/internal/metrics"
	"vcoins/risk-engine/repository"
)

// InsuranceFundService manages the insurance fund that covers liquidation deficits.
type InsuranceFundService struct {
	fundRepo repository.InsuranceFundRepository
	rdb      *redis.Client
}

func NewInsuranceFundService(
	fundRepo repository.InsuranceFundRepository,
	rdb *redis.Client,
) *InsuranceFundService {
	return &InsuranceFundService{fundRepo: fundRepo, rdb: rdb}
}

const insuranceFundCacheKey = "insurance_fund:%s"

// GetBalance returns the current insurance fund balance for a currency.
func (s *InsuranceFundService) GetBalance(ctx context.Context, currency string) (decimal.Decimal, error) {
	// Try Redis cache first.
	key := fmt.Sprintf(insuranceFundCacheKey, currency)
	val, err := s.rdb.Get(ctx, key).Result()
	if err == nil {
		balance, _ := decimal.NewFromString(val)
		return balance, nil
	}

	// Fallback to DB.
	balance, err := s.fundRepo.GetBalance(ctx, currency)
	if err != nil {
		return decimal.Zero, err
	}

	// Cache for 30 seconds.
	s.rdb.Set(ctx, key, balance.String(), 30*time.Second)
	return balance, nil
}

// CreditFund adds to the insurance fund.
func (s *InsuranceFundService) CreditFund(
	ctx context.Context, amount decimal.Decimal,
	currency string, sourceType, sourceID string,
) error {
	entry := &domain.InsuranceFundEntry{
		ID:         uuid.New(),
		Currency:   currency,
		Amount:     amount,
		Direction:  domain.FundDirectionCredit,
		SourceType: domain.FundSourceType(sourceType),
		SourceID:   sourceID,
		CreatedAt:  time.Now().UTC(),
	}

	if err := s.fundRepo.CreateHistoryEntry(ctx, entry); err != nil {
		return fmt.Errorf("create history: %w", err)
	}

	if err := s.fundRepo.UpdateBalance(ctx, currency, amount); err != nil {
		return fmt.Errorf("update balance: %w", err)
	}

	// Update cache.
	key := fmt.Sprintf(insuranceFundCacheKey, currency)
	s.rdb.IncrByFloat(ctx, key, amount.InexactFloat64())

	// Update Prometheus metric.
	bal, _ := s.GetBalance(ctx, currency)
	f, _ := bal.Float64()
	metrics.InsuranceFundBalance.WithLabelValues(currency).Set(f)

	return nil
}

// DebitFund removes from the insurance fund.
func (s *InsuranceFundService) DebitFund(
	ctx context.Context, amount decimal.Decimal,
	currency string, sourceType, sourceID string,
) error {
	balance, err := s.GetBalance(ctx, currency)
	if err != nil {
		return err
	}
	if balance.LessThan(amount) {
		return &domain.RiskError{Code: domain.ErrCodeInsufficientFund, Message: "insurance fund insufficient"}
	}

	entry := &domain.InsuranceFundEntry{
		ID:         uuid.New(),
		Currency:   currency,
		Amount:     amount,
		Direction:  domain.FundDirectionDebit,
		SourceType: domain.FundSourceType(sourceType),
		SourceID:   sourceID,
		CreatedAt:  time.Now().UTC(),
	}

	if err := s.fundRepo.CreateHistoryEntry(ctx, entry); err != nil {
		return fmt.Errorf("create history: %w", err)
	}

	if err := s.fundRepo.UpdateBalance(ctx, currency, amount.Neg()); err != nil {
		return fmt.Errorf("update balance: %w", err)
	}

	key := fmt.Sprintf(insuranceFundCacheKey, currency)
	s.rdb.IncrByFloat(ctx, key, amount.Neg().InexactFloat64())

	bal, _ := s.GetBalance(ctx, currency)
	f, _ := bal.Float64()
	metrics.InsuranceFundBalance.WithLabelValues(currency).Set(f)

	return nil
}

// GetFundHistory returns insurance fund transaction history.
func (s *InsuranceFundService) GetFundHistory(
	ctx context.Context, currency string, start, end time.Time,
) ([]domain.InsuranceFundEntry, error) {
	return s.fundRepo.GetHistory(ctx, currency, start, end)
}

// GetFundStats returns aggregate fund statistics.
func (s *InsuranceFundService) GetFundStats(ctx context.Context) (*domain.InsuranceFundStats, error) {
	balances, err := s.fundRepo.GetAllBalances(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	thirtyDaysAgo := now.Add(-30 * 24 * time.Hour)

	history, _ := s.fundRepo.GetHistory(ctx, "USDT", thirtyDaysAgo, now)

	var fees, equity decimal.Decimal
	for _, h := range history {
		if h.SourceType == domain.FundSourceLiquidationFee && h.Direction == domain.FundDirectionCredit {
			fees = fees.Add(h.Amount)
		}
		if h.SourceType == domain.FundSourceNegativeEquity && h.Direction == domain.FundDirectionDebit {
			equity = equity.Add(h.Amount)
		}
	}

	utilRate := decimal.Zero
	if fees.IsPositive() {
		utilRate = equity.Div(fees)
	}

	return &domain.InsuranceFundStats{
		Balances:            balances,
		LiquidationFees30d:  fees,
		NegativeEquity30d:   equity,
		FundUtilizationRate: utilRate,
	}, nil
}
