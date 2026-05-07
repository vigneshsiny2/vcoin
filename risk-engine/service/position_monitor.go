package service

import (
	"context"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"

	"vcoins/risk-engine/domain"
	"vcoins/risk-engine/events"
	"vcoins/risk-engine/internal/cache"
	"vcoins/risk-engine/internal/margin"
	"vcoins/risk-engine/internal/metrics"
)

// LedgerClient is an interface for calling the ledger service.
type LedgerClient interface {
	ProcessLiquidation(ctx context.Context, req LiquidationLedgerRequest) (string, error)
	ProcessFundingFee(ctx context.Context, req FundingFeeLedgerRequest) (string, error)
	GetUserFuturesBalance(ctx context.Context, userID string) (decimal.Decimal, error)
}

type LiquidationLedgerRequest struct {
	ReferenceID  string          `json:"reference_id"`
	UserID       string          `json:"user_id"`
	Symbol       string          `json:"symbol"`
	Side         string          `json:"side"`
	Quantity     decimal.Decimal `json:"quantity"`
	EntryPrice   decimal.Decimal `json:"entry_price"`
	LiqPrice     decimal.Decimal `json:"liquidation_price"`
	LossAmount   decimal.Decimal `json:"loss_amount"`
	InsuranceFee decimal.Decimal `json:"insurance_fee"`
}

type FundingFeeLedgerRequest struct {
	ReferenceID string          `json:"reference_id"`
	UserID      string          `json:"user_id"`
	Symbol      string          `json:"symbol"`
	FeeAmount   decimal.Decimal `json:"fee_amount"`
	Direction   string          `json:"direction"`
}

// PositionMonitor watches all open positions in real-time.
type PositionMonitor struct {
	cache       *cache.PositionCache
	calc        *margin.Calculator
	riskParams  *RiskParamService
	liqEngine   *LiquidationEngine
	publisher   events.RiskEventPublisher
	ledger      LedgerClient
	rdb         *redis.Client
}

func NewPositionMonitor(
	cache *cache.PositionCache,
	calc *margin.Calculator,
	riskParams *RiskParamService,
	liqEngine *LiquidationEngine,
	publisher events.RiskEventPublisher,
	ledger LedgerClient,
	rdb *redis.Client,
) *PositionMonitor {
	return &PositionMonitor{
		cache: cache, calc: calc, riskParams: riskParams,
		liqEngine: liqEngine, publisher: publisher,
		ledger: ledger, rdb: rdb,
	}
}

// Start subscribes to Redis price updates and monitors positions continuously.
func (pm *PositionMonitor) Start(ctx context.Context) {
	// Load positions into cache.
	metrics.PositionsMonitored.Set(float64(pm.cache.Size()))
	log.Printf("position monitor started, tracking %d positions", pm.cache.Size())

	pubsub := pm.rdb.PSubscribe(ctx, "prices:ticker:*")
	defer pubsub.Close()

	ch := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			log.Println("position monitor stopping")
			return
		case msg := <-ch:
			if msg == nil {
				continue
			}
			symbol := msg.Channel[len("prices:ticker:"):]
			price, err := decimal.NewFromString(msg.Payload)
			if err != nil {
				continue
			}
			start := time.Now()
			pm.onPriceUpdate(ctx, symbol, price)
			metrics.PriceUpdateLatency.Observe(time.Since(start).Seconds())
		}
	}
}

func (pm *PositionMonitor) onPriceUpdate(ctx context.Context, symbol string, price decimal.Decimal) {
	pm.cache.UpdatePrice(symbol, price)

	positions := pm.cache.GetAllPositionsForSymbol(symbol)
	if len(positions) == 0 {
		return
	}

	risk, err := pm.riskParams.GetRiskParams(ctx, symbol, string(domain.MarketTypeFutures))
	if err != nil || risk == nil {
		return
	}

	var atRiskCount, marginCallCount int

	for _, pos := range positions {
		userBalance, _ := pm.ledger.GetUserFuturesBalance(ctx, pos.UserID.String())
		info := pm.calc.CalculateMarginInfo(pos, price, *risk, userBalance)

		if info.IsLiquidatable {
			pm.liqEngine.Enqueue(pos, price)
			continue
		}

		if info.IsMarginCall {
			marginCallCount++
			_ = pm.publisher.PublishMarginCall(ctx, events.MarginCallTriggered{
				UserID: pos.UserID.String(), Symbol: symbol,
				MarginRatio: info.MarginRatio, Timestamp: time.Now().UTC(),
			})
		} else if info.IsAtRisk {
			atRiskCount++
			_ = pm.publisher.PublishAtRisk(ctx, events.PositionAtRisk{
				UserID: pos.UserID.String(), Symbol: symbol,
				MarginRatio: info.MarginRatio, Timestamp: time.Now().UTC(),
			})
		}
	}

	metrics.AtRiskPositions.WithLabelValues(symbol).Set(float64(atRiskCount))
	metrics.MarginCallPositions.WithLabelValues(symbol).Set(float64(marginCallCount))
}

// GetMarginInfo computes live margin info for a user's position.
func (pm *PositionMonitor) GetMarginInfo(ctx context.Context, userID, symbol string) (*domain.MarginInfo, error) {
	pos := pm.cache.GetPositionByStr(userID, symbol)
	if pos == nil {
		return nil, &domain.RiskError{Code: domain.ErrCodePositionNotFound, Message: "no open position"}
	}

	price, ok := pm.cache.GetPrice(symbol)
	if !ok {
		return nil, &domain.RiskError{Code: domain.ErrCodeInternalError, Message: "price not available"}
	}

	risk, err := pm.riskParams.GetRiskParams(ctx, symbol, string(domain.MarketTypeFutures))
	if err != nil || risk == nil {
		return nil, &domain.RiskError{Code: domain.ErrCodeInternalError, Message: "risk params not available"}
	}

	userBalance, _ := pm.ledger.GetUserFuturesBalance(ctx, userID)
	return pm.calc.CalculateMarginInfo(*pos, price, *risk, userBalance), nil
}
