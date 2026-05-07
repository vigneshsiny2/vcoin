package service

import (
	"context"
	"fmt"
	"log"
	"sync"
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

const liquidationLockTTL = 30 * time.Second

// LiquidationEngine processes positions that need to be liquidated.
type LiquidationEngine struct {
	mu         sync.Mutex
	queue      map[string]liquidationItem // positionID → item (dedup)
	processing sync.WaitGroup

	cache         *cache.PositionCache
	calc          *margin.Calculator
	riskParams    *RiskParamService
	liqRepo       repository.LiquidationRepository
	insuranceSvc  *InsuranceFundService
	adlSvc        *ADLService
	ledger        LedgerClient
	publisher     events.RiskEventPublisher
	rdb           *redis.Client
}

type liquidationItem struct {
	Position     domain.Position
	CurrentPrice decimal.Decimal
}

func NewLiquidationEngine(
	cache *cache.PositionCache,
	calc *margin.Calculator,
	riskParams *RiskParamService,
	liqRepo repository.LiquidationRepository,
	insuranceSvc *InsuranceFundService,
	adlSvc *ADLService,
	ledger LedgerClient,
	publisher events.RiskEventPublisher,
	rdb *redis.Client,
) *LiquidationEngine {
	return &LiquidationEngine{
		queue: make(map[string]liquidationItem),
		cache: cache, calc: calc, riskParams: riskParams,
		liqRepo: liqRepo, insuranceSvc: insuranceSvc,
		adlSvc: adlSvc, ledger: ledger,
		publisher: publisher, rdb: rdb,
	}
}

// Enqueue adds a position to the liquidation queue (deduplicates).
func (le *LiquidationEngine) Enqueue(pos domain.Position, currentPrice decimal.Decimal) {
	le.mu.Lock()
	defer le.mu.Unlock()
	key := pos.ID.String()
	if _, exists := le.queue[key]; !exists {
		le.queue[key] = liquidationItem{Position: pos, CurrentPrice: currentPrice}
	}
}

// Start processes the liquidation queue continuously.
func (le *LiquidationEngine) Start(ctx context.Context) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			le.processing.Wait()
			return
		case <-ticker.C:
			le.processQueue(ctx)
		}
	}
}

func (le *LiquidationEngine) processQueue(ctx context.Context) {
	le.mu.Lock()
	items := make([]liquidationItem, 0, len(le.queue))
	for _, item := range le.queue {
		items = append(items, item)
	}
	le.queue = make(map[string]liquidationItem)
	le.mu.Unlock()

	for _, item := range items {
		le.processing.Add(1)
		go func(it liquidationItem) {
			defer le.processing.Done()
			if err := le.processLiquidation(ctx, it.Position, it.CurrentPrice); err != nil {
				log.Printf("liquidation failed position=%s: %v", it.Position.ID.String(), err)
			}
		}(item)
	}
}

func (le *LiquidationEngine) processLiquidation(ctx context.Context, pos domain.Position, currentPrice decimal.Decimal) error {
	start := time.Now()
	defer func() {
		metrics.LiquidationDuration.Observe(time.Since(start).Seconds())
	}()

	// Step 1: Re-verify position is still liquidatable.
	risk, err := le.riskParams.GetRiskParams(ctx, pos.Symbol, string(domain.MarketTypeFutures))
	if err != nil || risk == nil {
		return fmt.Errorf("get risk params: %w", err)
	}

	userBalance, _ := le.ledger.GetUserFuturesBalance(ctx, pos.UserID.String())
	info := le.calc.CalculateMarginInfo(pos, currentPrice, *risk, userBalance)
	if !info.IsLiquidatable {
		return nil // price moved back — no longer liquidatable
	}

	// Step 2: Distributed lock.
	lockKey := fmt.Sprintf("liquidation_lock:%s", pos.ID.String())
	acquired, err := le.rdb.SetNX(ctx, lockKey, "1", liquidationLockTTL).Result()
	if err != nil || !acquired {
		return &domain.RiskError{Code: domain.ErrCodeLockFailed, Message: "liquidation lock not acquired"}
	}
	defer le.rdb.Del(ctx, lockKey)

	// Step 3: Calculate liquidation amounts.
	liqPrice := info.LiquidationPrice
	bankruptcyPrice := info.BankruptcyPrice
	lossAmount, insuranceFee := le.calc.CalculateLiquidationLoss(pos, liqPrice, risk.LiquidationFeeRate)

	// Step 4: Call ledger service (atomic).
	refID := fmt.Sprintf("liq:%s", pos.ID.String())
	txnID, err := le.ledger.ProcessLiquidation(ctx, LiquidationLedgerRequest{
		ReferenceID: refID,
		UserID:      pos.UserID.String(),
		Symbol:      pos.Symbol,
		Side:        string(pos.Side),
		Quantity:    pos.Quantity,
		EntryPrice:  pos.EntryPrice,
		LiqPrice:    liqPrice,
		LossAmount:  lossAmount,
		InsuranceFee: insuranceFee,
	})
	if err != nil {
		return &domain.RiskError{Code: domain.ErrCodeLedgerFailed, Message: "ledger call failed"}
	}

	// Step 5: Record liquidation.
	record := &domain.LiquidationRecord{
		ID:                        uuid.New(),
		PositionID:                pos.ID,
		UserID:                    pos.UserID,
		Symbol:                    pos.Symbol,
		Side:                      pos.Side,
		Quantity:                  pos.Quantity,
		EntryPrice:                pos.EntryPrice,
		LiquidationPrice:          liqPrice,
		BankruptcyPrice:           bankruptcyPrice,
		LossAmount:                lossAmount,
		InsuranceFundContribution: insuranceFee,
		LedgerTransactionID:       txnID,
		CreatedAt:                 time.Now().UTC(),
	}
	_ = le.liqRepo.CreateLiquidation(ctx, record)

	// Step 6: Credit insurance fund.
	_ = le.insuranceSvc.CreditFund(ctx, insuranceFee, "USDT",
		string(domain.FundSourceLiquidationFee), pos.ID.String())

	// Step 7: Handle negative equity (loss > margin).
	deficit := lossAmount.Abs().Sub(pos.Margin)
	if deficit.IsPositive() {
		if err := le.handleNegativeEquity(ctx, pos, deficit); err != nil {
			log.Printf("negative equity handling failed: %v", err)
		}
	}

	// Step 8: Update cache (remove liquidated position).
	le.cache.RemovePosition(pos.UserID, pos.Symbol)
	metrics.PositionsMonitored.Set(float64(le.cache.Size()))
	metrics.LiquidationsTotal.Inc()

	// Step 9: Publish event.
	_ = le.publisher.PublishLiquidation(ctx, events.LiquidationExecuted{
		PositionID:      pos.ID.String(),
		UserID:          pos.UserID.String(),
		Symbol:          pos.Symbol,
		LiquidationPrice: liqPrice,
		LossAmount:      lossAmount,
		InsuranceFundUsed: insuranceFee,
		Timestamp:       time.Now().UTC(),
	})

	return nil
}

func (le *LiquidationEngine) handleNegativeEquity(ctx context.Context, pos domain.Position, deficit decimal.Decimal) error {
	// Check insurance fund.
	fundBalance, err := le.insuranceSvc.GetBalance(ctx, "USDT")
	if err != nil {
		return err
	}

	if fundBalance.GreaterThanOrEqual(deficit) {
		// Insurance fund covers it.
		return le.insuranceSvc.DebitFund(ctx, deficit, "USDT",
			string(domain.FundSourceNegativeEquity), pos.ID.String())
	}

	// Insurance fund insufficient — trigger ADL.
	// Cover what we can from insurance.
	if fundBalance.IsPositive() {
		_ = le.insuranceSvc.DebitFund(ctx, fundBalance, "USDT",
			string(domain.FundSourceNegativeEquity), pos.ID.String())
	}

	remainder := deficit.Sub(fundBalance)
	return le.adlSvc.TriggerADL(ctx, pos, remainder)
}

// ForceForce liquidation (admin endpoint — SuperAdmin only).
func (le *LiquidationEngine) ForceLiquidate(ctx context.Context, positionID string) error {
	pid, _ := uuid.Parse(positionID)
	pos := le.cache.GetPosition(pid, "")
	if pos == nil {
		return &domain.RiskError{Code: domain.ErrCodePositionNotFound, Message: "position not found in cache"}
	}
	price, ok := le.cache.GetPrice(pos.Symbol)
	if !ok {
		return &domain.RiskError{Code: domain.ErrCodeInternalError, Message: "price not available"}
	}
	return le.processLiquidation(ctx, *pos, price)
}

// Drain waits for all in-progress liquidations to complete.
func (le *LiquidationEngine) Drain() { le.processing.Wait() }
