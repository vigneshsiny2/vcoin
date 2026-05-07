package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"vcoins/risk-engine/domain"
)

var ErrRiskParamsNotFound = errors.New("risk parameters not found")

// RiskRepository manages risk parameter persistence.
type RiskRepository interface {
	GetRiskParams(ctx context.Context, symbol string, marketType domain.MarketType) (*domain.RiskParameters, error)
	GetAllRiskParams(ctx context.Context) ([]domain.RiskParameters, error)
	CreateRiskParams(ctx context.Context, params *domain.RiskParameters) error
	UpdateRiskParams(ctx context.Context, params *domain.RiskParameters) error
}

type riskRepoImpl struct{ db *gorm.DB }

func NewRiskRepository(db *gorm.DB) RiskRepository { return &riskRepoImpl{db: db} }

func (r *riskRepoImpl) GetRiskParams(ctx context.Context, symbol string, marketType domain.MarketType) (*domain.RiskParameters, error) {
	var p domain.RiskParameters
	err := r.db.WithContext(ctx).Where("symbol = ? AND market_type = ?", symbol, marketType).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrRiskParamsNotFound
	}
	return &p, err
}

func (r *riskRepoImpl) GetAllRiskParams(ctx context.Context) ([]domain.RiskParameters, error) {
	var params []domain.RiskParameters
	return params, r.db.WithContext(ctx).Where("is_active = ?", true).Find(&params).Error
}

func (r *riskRepoImpl) CreateRiskParams(ctx context.Context, p *domain.RiskParameters) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	p.CreatedAt = time.Now().UTC()
	p.UpdatedAt = p.CreatedAt
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *riskRepoImpl) UpdateRiskParams(ctx context.Context, p *domain.RiskParameters) error {
	p.UpdatedAt = time.Now().UTC()
	return r.db.WithContext(ctx).Save(p).Error
}

// ═══════════════════════════════════════════════════════════════════════════
// Liquidation Repository
// ═══════════════════════════════════════════════════════════════════════════

// LiquidationRepository stores liquidation records.
type LiquidationRepository interface {
	CreateLiquidation(ctx context.Context, record *domain.LiquidationRecord) error
	GetLiquidationByPositionID(ctx context.Context, positionID uuid.UUID) (*domain.LiquidationRecord, error)
	GetUserLiquidations(ctx context.Context, userID uuid.UUID) ([]domain.LiquidationRecord, error)
	GetLiquidationStats(ctx context.Context, start, end time.Time) (*domain.LiquidationStats, error)
	GetRecentLiquidations(ctx context.Context, limit int) ([]domain.LiquidationRecord, error)
}

type liqRepoImpl struct{ db *gorm.DB }

func NewLiquidationRepository(db *gorm.DB) LiquidationRepository { return &liqRepoImpl{db: db} }

func (r *liqRepoImpl) CreateLiquidation(ctx context.Context, rec *domain.LiquidationRecord) error {
	if rec.ID == uuid.Nil {
		rec.ID = uuid.New()
	}
	rec.CreatedAt = time.Now().UTC()
	return r.db.WithContext(ctx).Create(rec).Error
}

func (r *liqRepoImpl) GetLiquidationByPositionID(ctx context.Context, posID uuid.UUID) (*domain.LiquidationRecord, error) {
	var rec domain.LiquidationRecord
	err := r.db.WithContext(ctx).Where("position_id = ?", posID).First(&rec).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &rec, err
}

func (r *liqRepoImpl) GetUserLiquidations(ctx context.Context, userID uuid.UUID) ([]domain.LiquidationRecord, error) {
	var recs []domain.LiquidationRecord
	return recs, r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").Find(&recs).Error
}

func (r *liqRepoImpl) GetLiquidationStats(ctx context.Context, start, end time.Time) (*domain.LiquidationStats, error) {
	var stats domain.LiquidationStats
	row := r.db.WithContext(ctx).Model(&domain.LiquidationRecord{}).
		Where("created_at BETWEEN ? AND ?", start, end).
		Select("COUNT(*) as total_liquidations, COALESCE(SUM(loss_amount),0) as total_loss_amount, COALESCE(SUM(insurance_fund_contribution),0) as total_insurance_used, COALESCE(AVG(quantity * liquidation_price),0) as avg_liquidation_size").
		Row()
	err := row.Scan(&stats.TotalLiquidations, &stats.TotalLossAmount, &stats.TotalInsuranceUsed, &stats.AvgLiquidationSize)
	return &stats, err
}

func (r *liqRepoImpl) GetRecentLiquidations(ctx context.Context, limit int) ([]domain.LiquidationRecord, error) {
	var recs []domain.LiquidationRecord
	return recs, r.db.WithContext(ctx).Order("created_at DESC").Limit(limit).Find(&recs).Error
}

// ═══════════════════════════════════════════════════════════════════════════
// ADL Repository
// ═══════════════════════════════════════════════════════════════════════════

// ADLRepository stores ADL records.
type ADLRepository interface {
	CreateADLRecord(ctx context.Context, record *domain.ADLRecord) error
}

type adlRepoImpl struct{ db *gorm.DB }

func NewADLRepository(db *gorm.DB) ADLRepository { return &adlRepoImpl{db: db} }

func (r *adlRepoImpl) CreateADLRecord(ctx context.Context, rec *domain.ADLRecord) error {
	if rec.ID == uuid.Nil {
		rec.ID = uuid.New()
	}
	rec.CreatedAt = time.Now().UTC()
	return r.db.WithContext(ctx).Create(rec).Error
}

// ═══════════════════════════════════════════════════════════════════════════
// Insurance Fund Repository
// ═══════════════════════════════════════════════════════════════════════════

// InsuranceFundRepository manages insurance fund balance and history.
type InsuranceFundRepository interface {
	GetBalance(ctx context.Context, currency string) (decimal.Decimal, error)
	GetAllBalances(ctx context.Context) ([]domain.InsuranceFundBalance, error)
	UpdateBalance(ctx context.Context, currency string, delta decimal.Decimal) error
	CreateHistoryEntry(ctx context.Context, entry *domain.InsuranceFundEntry) error
	GetHistory(ctx context.Context, currency string, start, end time.Time) ([]domain.InsuranceFundEntry, error)
}

type insuranceRepoImpl struct{ db *gorm.DB }

func NewInsuranceFundRepository(db *gorm.DB) InsuranceFundRepository { return &insuranceRepoImpl{db: db} }

func (r *insuranceRepoImpl) GetBalance(ctx context.Context, currency string) (decimal.Decimal, error) {
	var b domain.InsuranceFundBalance
	err := r.db.WithContext(ctx).Where("currency = ?", currency).First(&b).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return decimal.Zero, nil
	}
	return b.Balance, err
}

func (r *insuranceRepoImpl) GetAllBalances(ctx context.Context) ([]domain.InsuranceFundBalance, error) {
	var balances []domain.InsuranceFundBalance
	return balances, r.db.WithContext(ctx).Find(&balances).Error
}

func (r *insuranceRepoImpl) UpdateBalance(ctx context.Context, currency string, delta decimal.Decimal) error {
	result := r.db.WithContext(ctx).Exec(
		"INSERT INTO insurance_fund_balances (currency, balance) VALUES (?, ?) ON CONFLICT (currency) DO UPDATE SET balance = insurance_fund_balances.balance + ?",
		currency, delta, delta,
	)
	return result.Error
}

func (r *insuranceRepoImpl) CreateHistoryEntry(ctx context.Context, entry *domain.InsuranceFundEntry) error {
	if entry.ID == uuid.Nil {
		entry.ID = uuid.New()
	}
	entry.CreatedAt = time.Now().UTC()
	return r.db.WithContext(ctx).Create(entry).Error
}

func (r *insuranceRepoImpl) GetHistory(ctx context.Context, currency string, start, end time.Time) ([]domain.InsuranceFundEntry, error) {
	var entries []domain.InsuranceFundEntry
	return entries, r.db.WithContext(ctx).Where("currency = ? AND created_at BETWEEN ? AND ?", currency, start, end).Order("created_at DESC").Find(&entries).Error
}

// ═══════════════════════════════════════════════════════════════════════════
// Funding Fee Repository
// ═══════════════════════════════════════════════════════════════════════════

// FundingFeeRepository stores funding fee records and rates.
type FundingFeeRepository interface {
	CreateFundingFeeRecord(ctx context.Context, record *domain.FundingFeeRecord) error
	GetUserFundingFees(ctx context.Context, userID uuid.UUID, start, end time.Time) ([]domain.FundingFeeRecord, error)
	GetFundingRate(ctx context.Context, symbol string) (decimal.Decimal, error)
	UpsertFundingRate(ctx context.Context, symbol string, rate decimal.Decimal) error
}

type fundingRepoImpl struct{ db *gorm.DB }

func NewFundingFeeRepository(db *gorm.DB) FundingFeeRepository { return &fundingRepoImpl{db: db} }

func (r *fundingRepoImpl) CreateFundingFeeRecord(ctx context.Context, rec *domain.FundingFeeRecord) error {
	if rec.ID == uuid.Nil {
		rec.ID = uuid.New()
	}
	rec.CreatedAt = time.Now().UTC()
	return r.db.WithContext(ctx).Create(rec).Error
}

func (r *fundingRepoImpl) GetUserFundingFees(ctx context.Context, userID uuid.UUID, start, end time.Time) ([]domain.FundingFeeRecord, error) {
	var recs []domain.FundingFeeRecord
	return recs, r.db.WithContext(ctx).Where("user_id = ? AND created_at BETWEEN ? AND ?", userID, start, end).Order("created_at DESC").Find(&recs).Error
}

type fundingRateRow struct {
	Symbol string          `gorm:"primaryKey"`
	Rate   decimal.Decimal `gorm:"type:numeric(18,10)"`
}

func (fundingRateRow) TableName() string { return "funding_rates" }

func (r *fundingRepoImpl) GetFundingRate(ctx context.Context, symbol string) (decimal.Decimal, error) {
	var row fundingRateRow
	err := r.db.WithContext(ctx).Where("symbol = ?", symbol).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return decimal.NewFromFloat(0.0001), nil
	}
	return row.Rate, err
}

func (r *fundingRepoImpl) UpsertFundingRate(ctx context.Context, symbol string, rate decimal.Decimal) error {
	return r.db.WithContext(ctx).Exec(
		"INSERT INTO funding_rates (symbol, rate) VALUES (?, ?) ON CONFLICT (symbol) DO UPDATE SET rate = ?",
		symbol, rate, rate,
	).Error
}

// ═══════════════════════════════════════════════════════════════════════════
// Position Loader (reads from order-service DB or API)
// ═══════════════════════════════════════════════════════════════════════════

// PositionRepository reads positions (from order-service's positions table).
type PositionRepository interface {
	GetAllOpenPositions(ctx context.Context) ([]domain.Position, error)
	GetAtRiskPositions(ctx context.Context) ([]domain.Position, error)
}

type positionRepoImpl struct{ db *gorm.DB }

func NewPositionRepository(db *gorm.DB) PositionRepository { return &positionRepoImpl{db: db} }

func (r *positionRepoImpl) GetAllOpenPositions(ctx context.Context) ([]domain.Position, error) {
	var positions []domain.Position
	return positions, r.db.WithContext(ctx).Where("status = ?", domain.PositionStatusOpen).Find(&positions).Error
}

func (r *positionRepoImpl) GetAtRiskPositions(ctx context.Context) ([]domain.Position, error) {
	// At-risk detection is done in memory via the position cache.
	// This repo method is a fallback for admin queries.
	return r.GetAllOpenPositions(ctx)
}
