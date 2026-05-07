package service

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"

	"vcoins/risk-engine/domain"
	"vcoins/risk-engine/repository"
)

// RiskParamService manages risk parameters with Redis caching.
type RiskParamService struct {
	repo repository.RiskRepository
	rdb  *redis.Client
}

func NewRiskParamService(
	repo repository.RiskRepository,
	rdb *redis.Client,
) *RiskParamService {
	return &RiskParamService{repo: repo, rdb: rdb}
}

const riskParamCacheKey = "risk_params:%s:%s"
const riskParamCacheTTL = 5 * time.Minute

var (
	maxAllowedLeverage       = 125
	minMaintenanceMarginRate = decimal.NewFromFloat(0.004)
	minLiquidationFeeRate    = decimal.NewFromFloat(0.0005)
)

// GetRiskParams returns risk parameters for a symbol, with Redis caching.
func (s *RiskParamService) GetRiskParams(ctx context.Context, symbol, marketType string) (*domain.RiskParameters, error) {
	key := fmt.Sprintf(riskParamCacheKey, symbol, marketType)

	// Try cache.
	val, err := s.rdb.HGetAll(ctx, key).Result()
	if err == nil && len(val) > 0 {
		return parseRiskParamsFromCache(val, symbol, marketType), nil
	}

	// Fallback to DB.
	params, err := s.repo.GetRiskParams(ctx, symbol, domain.MarketType(marketType))
	if err != nil {
		return nil, err
	}

	// Cache.
	s.cacheParams(ctx, key, params)
	return params, nil
}

// UpdateRiskParams validates and updates risk parameters.
func (s *RiskParamService) UpdateRiskParams(ctx context.Context, params domain.RiskParameters, adminID string) error {
	// Safety validations.
	if params.MaxLeverage > maxAllowedLeverage {
		return &domain.RiskError{
			Code:    domain.ErrCodeInvalidRiskParam,
			Message: fmt.Sprintf("max leverage %d exceeds allowed maximum %d", params.MaxLeverage, maxAllowedLeverage),
		}
	}
	if params.MaintenanceMarginRate.LessThan(minMaintenanceMarginRate) {
		return &domain.RiskError{
			Code:    domain.ErrCodeInvalidRiskParam,
			Message: fmt.Sprintf("maintenance margin rate %s below minimum %s", params.MaintenanceMarginRate.String(), minMaintenanceMarginRate.String()),
		}
	}
	if params.LiquidationFeeRate.LessThan(minLiquidationFeeRate) {
		return &domain.RiskError{
			Code:    domain.ErrCodeInvalidRiskParam,
			Message: fmt.Sprintf("liquidation fee rate %s below minimum %s", params.LiquidationFeeRate.String(), minLiquidationFeeRate.String()),
		}
	}
	if params.LiquidationFeeRate.IsZero() {
		return &domain.RiskError{
			Code:    domain.ErrCodeInvalidRiskParam,
			Message: "liquidation fee rate cannot be zero",
		}
	}

	params.UpdatedBy = &adminID
	params.UpdatedAt = time.Now().UTC()

	if err := s.repo.UpdateRiskParams(ctx, &params); err != nil {
		return fmt.Errorf("update risk params: %w", err)
	}

	// Invalidate cache.
	key := fmt.Sprintf(riskParamCacheKey, params.Symbol, string(params.MarketType))
	s.rdb.Del(ctx, key)

	return nil
}

// GetAllRiskParams returns all risk parameters.
func (s *RiskParamService) GetAllRiskParams(ctx context.Context) ([]domain.RiskParameters, error) {
	return s.repo.GetAllRiskParams(ctx)
}

func (s *RiskParamService) cacheParams(ctx context.Context, key string, p *domain.RiskParameters) {
	s.rdb.HSet(ctx, key, map[string]interface{}{
		"max_leverage":            p.MaxLeverage,
		"maintenance_margin_rate": p.MaintenanceMarginRate.String(),
		"initial_margin_rate":     p.InitialMarginRate.String(),
		"liquidation_fee_rate":    p.LiquidationFeeRate.String(),
		"max_position_size":       p.MaxPositionSize.String(),
	})
	s.rdb.Expire(ctx, key, riskParamCacheTTL)
}

func parseRiskParamsFromCache(val map[string]string, symbol, marketType string) *domain.RiskParameters {
	mmr, _ := decimal.NewFromString(val["maintenance_margin_rate"])
	imr, _ := decimal.NewFromString(val["initial_margin_rate"])
	lfr, _ := decimal.NewFromString(val["liquidation_fee_rate"])
	mps, _ := decimal.NewFromString(val["max_position_size"])
	lev := 125
	if v, ok := val["max_leverage"]; ok {
		if parsed, err := decimal.NewFromString(v); err == nil {
			lev = int(parsed.IntPart())
		}
	}

	return &domain.RiskParameters{
		Symbol:                symbol,
		MarketType:            domain.MarketType(marketType),
		MaxLeverage:           lev,
		MaintenanceMarginRate: mmr,
		InitialMarginRate:     imr,
		LiquidationFeeRate:    lfr,
		MaxPositionSize:       mps,
		IsActive:              true,
	}
}
