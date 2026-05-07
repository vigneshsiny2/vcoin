package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"

	"vcoins/risk-engine/domain"
	"vcoins/risk-engine/events"
	"vcoins/risk-engine/internal/cache"
	"vcoins/risk-engine/internal/margin"
	"vcoins/risk-engine/internal/metrics"
	"vcoins/risk-engine/repository"
)

// FundingFeeEngine calculates and charges funding fees every 8 hours (perpetual futures).
type FundingFeeEngine struct {
	cache       *cache.PositionCache
	calc        *margin.Calculator
	fundingRepo repository.FundingFeeRepository
	publisher   events.RiskEventPublisher
	ledger      LedgerClient
	rdb         *redis.Client
}

func NewFundingFeeEngine(
	cache *cache.PositionCache,
	calc *margin.Calculator,
	fundingRepo repository.FundingFeeRepository,
	publisher events.RiskEventPublisher,
	ledger LedgerClient,
	rdb *redis.Client,
) *FundingFeeEngine {
	return &FundingFeeEngine{
		cache: cache, calc: calc,
		fundingRepo: fundingRepo, publisher: publisher,
		ledger: ledger, rdb: rdb,
	}
}

// Start schedules funding fee calculations at 00:00, 08:00, 16:00 UTC.
func (f *FundingFeeEngine) Start(ctx context.Context) {
	for {
		next := nextFundingTime(time.Now().UTC())
		wait := time.Until(next)
		log.Printf("funding fee engine: next run at %s (in %s)", next.Format(time.RFC3339), wait)

		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
			if err := f.calculateFundingFees(ctx); err != nil {
				log.Printf("funding fee calculation error: %v", err)
			}
		}
	}
}

func nextFundingTime(now time.Time) time.Time {
	h := now.Hour()
	var nextHour int
	switch {
	case h < 8:
		nextHour = 8
	case h < 16:
		nextHour = 16
	default:
		nextHour = 24 // midnight next day
	}
	next := time.Date(now.Year(), now.Month(), now.Day(), nextHour%24, 0, 0, 0, time.UTC)
	if nextHour == 24 {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

func (f *FundingFeeEngine) calculateFundingFees(ctx context.Context) error {
	positions := f.cache.GetAllPositions()
	if len(positions) == 0 {
		return nil
	}

	// Get funding rates and prices.
	symbolRates := make(map[string]decimal.Decimal)
	prices := f.cache.GetPrices()

	for _, pos := range positions {
		if _, ok := symbolRates[pos.Symbol]; !ok {
			rate, err := f.GetFundingRate(ctx, pos.Symbol)
			if err != nil {
				log.Printf("funding rate fetch failed for %s: %v", pos.Symbol, err)
				continue
			}
			symbolRates[pos.Symbol] = rate
		}
	}

	for _, pos := range positions {
		rate, ok := symbolRates[pos.Symbol]
		if !ok {
			continue
		}
		markPrice, ok := prices[pos.Symbol]
		if !ok {
			continue
		}

		feeAmount, direction := f.calc.CalculateFundingFee(pos, markPrice, rate)
		if feeAmount.IsZero() {
			continue
		}

		// Process through ledger.
		refID := fmt.Sprintf("funding:%s:%d", pos.ID.String(), time.Now().UTC().Unix())
		_, err := f.ledger.ProcessFundingFee(ctx, FundingFeeLedgerRequest{
			ReferenceID: refID,
			UserID:      pos.UserID.String(),
			Symbol:      pos.Symbol,
			FeeAmount:   feeAmount,
			Direction:   string(direction),
		})
		if err != nil {
			log.Printf("funding fee ledger call failed for %s: %v", pos.UserID.String(), err)
			continue
		}

		// Record.
		record := &domain.FundingFeeRecord{
			ID:          uuid.New(),
			UserID:      pos.UserID,
			PositionID:  pos.ID,
			Symbol:      pos.Symbol,
			Side:        pos.Side,
			Quantity:    pos.Quantity,
			MarkPrice:   markPrice,
			FundingRate: rate,
			FeeAmount:   feeAmount,
			Direction:   direction,
			CreatedAt:   time.Now().UTC(),
		}
		_ = f.fundingRepo.CreateFundingFeeRecord(ctx, record)

		// Publish event.
		_ = f.publisher.PublishFundingFee(ctx, events.FundingFeeCharged{
			UserID:    pos.UserID.String(),
			Symbol:    pos.Symbol,
			FeeAmount: feeAmount,
			Direction: string(direction),
			Rate:      rate,
			Timestamp: time.Now().UTC(),
		})

		if direction == domain.FundDirectionDebit {
			f64, _ := feeAmount.Float64()
			metrics.FundingFeesCollected.Add(f64)
		}
	}

	return nil
}

// GetFundingRate fetches the current funding rate for a symbol (from Binance, cached in Redis).
func (f *FundingFeeEngine) GetFundingRate(ctx context.Context, symbol string) (decimal.Decimal, error) {
	key := fmt.Sprintf("funding_rate:%s", symbol)
	val, err := f.rdb.Get(ctx, key).Result()
	if err == nil {
		rate, _ := decimal.NewFromString(val)
		return rate, nil
	}

	// Fallback to DB.
	rate, err := f.fundingRepo.GetFundingRate(ctx, symbol)
	if err != nil {
		// Default rate.
		return decimal.NewFromFloat(0.0001), nil
	}
	return rate, nil
}
