package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"vcoins/risk-engine/domain"
	"vcoins/risk-engine/events"
	"vcoins/risk-engine/internal/cache"
	"vcoins/risk-engine/internal/margin"
	"vcoins/risk-engine/internal/metrics"
	"vcoins/risk-engine/repository"
)

// ADLService handles auto-deleveraging when insurance fund is insufficient.
type ADLService struct {
	cache      *cache.PositionCache
	calc       *margin.Calculator
	riskParams *RiskParamService
	adlRepo    repository.ADLRepository
	publisher  events.RiskEventPublisher
	ledger     LedgerClient
}

func NewADLService(
	cache *cache.PositionCache,
	calc *margin.Calculator,
	riskParams *RiskParamService,
	adlRepo repository.ADLRepository,
	publisher events.RiskEventPublisher,
	ledger LedgerClient,
) *ADLService {
	return &ADLService{
		cache: cache, calc: calc, riskParams: riskParams,
		adlRepo: adlRepo, publisher: publisher, ledger: ledger,
	}
}

// TriggerADL deleverages counterparty positions to cover the deficit.
func (a *ADLService) TriggerADL(ctx context.Context, liquidatedPos domain.Position, deficit decimal.Decimal) error {
	// Step 1: Get opposite-side positions.
	allPositions := a.cache.GetAllPositionsForSymbol(liquidatedPos.Symbol)
	var candidates []domain.Position
	for _, p := range allPositions {
		if liquidatedPos.Side == domain.PositionSideLong && p.Side == domain.PositionSideShort {
			candidates = append(candidates, p)
		} else if liquidatedPos.Side == domain.PositionSideShort && p.Side == domain.PositionSideLong {
			candidates = append(candidates, p)
		}
	}

	if len(candidates) == 0 {
		log.Printf("ADL: no counterparty positions for %s", liquidatedPos.Symbol)
		return nil
	}

	// Step 2: Rank by ADL score.
	risk, _ := a.riskParams.GetRiskParams(ctx, liquidatedPos.Symbol, string(domain.MarketTypeFutures))
	maxLev := 125
	if risk != nil {
		maxLev = risk.MaxLeverage
	}
	prices := a.cache.GetPrices()
	ranked := a.calc.CalculateADLRanking(candidates, prices, maxLev)

	// Step 3: ADL price = bankruptcy price of liquidated position.
	adlPrice := a.calc.CalculateBankruptcyPrice(liquidatedPos)
	remaining := deficit

	for _, rp := range ranked {
		if remaining.LessThanOrEqual(decimal.Zero) {
			break
		}

		pos := rp.Position
		// How much of this position to close to cover remaining deficit.
		posNotional := pos.Quantity.Mul(adlPrice)
		if posNotional.IsZero() {
			continue
		}

		var closeQty decimal.Decimal
		if posNotional.GreaterThanOrEqual(remaining) {
			// Partial close of this position covers the deficit.
			closeQty = remaining.Div(adlPrice)
		} else {
			closeQty = pos.Quantity
		}

		// Record.
		record := &domain.ADLRecord{
			ID:                     uuid.New(),
			LiquidatedPositionID:   liquidatedPos.ID,
			CounterpartyPositionID: pos.ID,
			Symbol:                 pos.Symbol,
			Side:                   pos.Side,
			Quantity:               closeQty,
			ADLPrice:               adlPrice,
			CreatedAt:              time.Now().UTC(),
		}
		_ = a.adlRepo.CreateADLRecord(ctx, record)

		// Publish ADL event.
		_ = a.publisher.PublishADL(ctx, events.ADLTriggered{
			LiquidatedPositionID: liquidatedPos.ID.String(),
			CounterpartyUserID:   pos.UserID.String(),
			Symbol:               pos.Symbol,
			Quantity:             closeQty,
			ADLPrice:             adlPrice,
			Timestamp:            time.Now().UTC(),
		})

		remaining = remaining.Sub(closeQty.Mul(adlPrice))
		metrics.ADLEventsTotal.Inc()
	}

	return nil
}

// GetADLQueue returns the current ADL ranking for a symbol and side.
func (a *ADLService) GetADLQueue(ctx context.Context, symbol, side string) ([]domain.ADLRankedPosition, error) {
	positions := a.cache.GetAllPositionsForSymbol(symbol)
	var filtered []domain.Position
	for _, p := range positions {
		if string(p.Side) == side {
			filtered = append(filtered, p)
		}
	}

	risk, _ := a.riskParams.GetRiskParams(ctx, symbol, string(domain.MarketTypeFutures))
	maxLev := 125
	if risk != nil {
		maxLev = risk.MaxLeverage
	}
	prices := a.cache.GetPrices()
	return a.calc.CalculateADLRanking(filtered, prices, maxLev), nil
}

// GetUserADLRank returns the ADL rank for a specific user's position.
func (a *ADLService) GetUserADLRank(ctx context.Context, userID, symbol string) (int, error) {
	uid, _ := uuid.Parse(userID)
	pos := a.cache.GetPosition(uid, symbol)
	if pos == nil {
		return 0, &domain.RiskError{Code: domain.ErrCodePositionNotFound, Message: "no open position"}
	}

	queue, err := a.GetADLQueue(ctx, symbol, string(pos.Side))
	if err != nil {
		return 0, err
	}

	total := len(queue)
	for _, rp := range queue {
		if rp.Position.UserID == uid {
			// Return 1-5 indicator (5 = highest risk of ADL).
			bucket := 5 - (rp.Rank * 5 / (total + 1))
			if bucket < 1 {
				bucket = 1
			}
			return bucket, nil
		}
	}

	return 0, fmt.Errorf("user not found in ADL queue")
}
