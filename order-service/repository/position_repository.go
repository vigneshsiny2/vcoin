package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"vcoins/order-service/domain"
)

var ErrPositionNotFound = errors.New("position not found")

// PositionRepository defines data-access for futures positions.
type PositionRepository interface {
	CreatePosition(ctx context.Context, position *domain.Position) error
	UpdatePosition(ctx context.Context, position *domain.Position) error
	GetPosition(ctx context.Context, userID uuid.UUID, symbol string) (*domain.Position, error)
	GetUserOpenPositions(ctx context.Context, userID uuid.UUID) ([]domain.Position, error)
	GetAllOpenPositions(ctx context.Context) ([]domain.Position, error)
	ClosePosition(ctx context.Context, id uuid.UUID, realizedPnL decimal.Decimal) error
}

type positionRepoImpl struct{ db *gorm.DB }

func NewPositionRepository(db *gorm.DB) PositionRepository { return &positionRepoImpl{db: db} }

func (r *positionRepoImpl) CreatePosition(ctx context.Context, pos *domain.Position) error {
	if pos.ID == uuid.Nil {
		pos.ID = uuid.New()
	}
	return r.db.WithContext(ctx).Create(pos).Error
}

func (r *positionRepoImpl) UpdatePosition(ctx context.Context, pos *domain.Position) error {
	pos.UpdatedAt = time.Now().UTC()
	return r.db.WithContext(ctx).Save(pos).Error
}

func (r *positionRepoImpl) GetPosition(ctx context.Context, userID uuid.UUID, symbol string) (*domain.Position, error) {
	var pos domain.Position
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND symbol = ? AND status = ?", userID, symbol, domain.PositionStatusOpen).
		First(&pos).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrPositionNotFound
	}
	return &pos, err
}

func (r *positionRepoImpl) GetUserOpenPositions(ctx context.Context, userID uuid.UUID) ([]domain.Position, error) {
	var positions []domain.Position
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND status = ?", userID, domain.PositionStatusOpen).
		Order("opened_at DESC").Find(&positions).Error
	return positions, err
}

func (r *positionRepoImpl) GetAllOpenPositions(ctx context.Context) ([]domain.Position, error) {
	var positions []domain.Position
	err := r.db.WithContext(ctx).Where("status = ?", domain.PositionStatusOpen).Find(&positions).Error
	return positions, err
}

func (r *positionRepoImpl) ClosePosition(ctx context.Context, id uuid.UUID, realizedPnL decimal.Decimal) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&domain.Position{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":       domain.PositionStatusClosed,
			"realized_pnl": realizedPnL,
			"closed_at":    now,
			"updated_at":   now,
			"quantity":     decimal.Zero,
			"margin":       decimal.Zero,
		}).Error
}
