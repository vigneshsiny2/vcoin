package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"vcoins/order-service/domain"
)

var (
	ErrOrderNotFound    = errors.New("order not found")
	ErrDuplicateClientID = errors.New("duplicate client order ID")
)

// OrderRepository defines data-access for orders and fills.
type OrderRepository interface {
	CreateOrder(ctx context.Context, order *domain.Order) error
	UpdateOrder(ctx context.Context, order *domain.Order) error
	GetOrderByID(ctx context.Context, id uuid.UUID) (*domain.Order, error)
	GetOrderByClientID(ctx context.Context, clientOrderID string) (*domain.Order, error)
	GetUserOrders(ctx context.Context, userID uuid.UUID, filters domain.OrderFilters) ([]domain.Order, error)
	GetPendingOrders(ctx context.Context, symbol string) ([]domain.Order, error)
	GetPendingOrdersBefore(ctx context.Context, before time.Time) ([]domain.Order, error)
	CancelOrder(ctx context.Context, id, userID uuid.UUID) error
	GetOrderFills(ctx context.Context, orderID uuid.UUID) ([]domain.OrderFill, error)
	CreateOrderFill(ctx context.Context, fill *domain.OrderFill) error
	GetUserTrades(ctx context.Context, userID uuid.UUID, filters domain.OrderFilters) ([]domain.OrderFill, error)
}

type orderRepoImpl struct{ db *gorm.DB }

func NewOrderRepository(db *gorm.DB) OrderRepository { return &orderRepoImpl{db: db} }

func (r *orderRepoImpl) CreateOrder(ctx context.Context, order *domain.Order) error {
	if order.ID == uuid.Nil {
		order.ID = uuid.New()
	}
	order.CreatedAt = time.Now().UTC()
	order.UpdatedAt = order.CreatedAt
	result := r.db.WithContext(ctx).Create(order)
	if result.Error != nil && isDuplicateKey(result.Error) {
		return ErrDuplicateClientID
	}
	return result.Error
}

func (r *orderRepoImpl) UpdateOrder(ctx context.Context, order *domain.Order) error {
	order.UpdatedAt = time.Now().UTC()
	return r.db.WithContext(ctx).Save(order).Error
}

func (r *orderRepoImpl) GetOrderByID(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	var order domain.Order
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&order).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrOrderNotFound
	}
	return &order, err
}

func (r *orderRepoImpl) GetOrderByClientID(ctx context.Context, clientOrderID string) (*domain.Order, error) {
	var order domain.Order
	err := r.db.WithContext(ctx).Where("client_order_id = ?", clientOrderID).First(&order).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrOrderNotFound
	}
	return &order, err
}

func (r *orderRepoImpl) GetUserOrders(ctx context.Context, userID uuid.UUID, f domain.OrderFilters) ([]domain.Order, error) {
	q := r.db.WithContext(ctx).Where("user_id = ?", userID)
	if f.Symbol != "" {
		q = q.Where("symbol = ?", f.Symbol)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.MarketType != "" {
		q = q.Where("market_type = ?", f.MarketType)
	}
	if f.StartTime != nil {
		q = q.Where("created_at >= ?", *f.StartTime)
	}
	if f.EndTime != nil {
		q = q.Where("created_at <= ?", *f.EndTime)
	}

	limit := f.Limit
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	q = q.Order("created_at DESC").Limit(limit).Offset(f.Offset)

	var orders []domain.Order
	return orders, q.Find(&orders).Error
}

func (r *orderRepoImpl) GetPendingOrders(ctx context.Context, symbol string) ([]domain.Order, error) {
	var orders []domain.Order
	err := r.db.WithContext(ctx).
		Where("symbol = ? AND status IN (?, ?)", symbol, domain.OrderStatusAccepted, domain.OrderStatusPartiallyFilled).
		Find(&orders).Error
	return orders, err
}

func (r *orderRepoImpl) GetPendingOrdersBefore(ctx context.Context, before time.Time) ([]domain.Order, error) {
	var orders []domain.Order
	err := r.db.WithContext(ctx).
		Where("status IN (?, ?) AND created_at < ?", domain.OrderStatusAccepted, domain.OrderStatusPartiallyFilled, before).
		Find(&orders).Error
	return orders, err
}

func (r *orderRepoImpl) CancelOrder(ctx context.Context, id, userID uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Model(&domain.Order{}).
		Where("id = ? AND user_id = ? AND status IN (?, ?)", id, userID, domain.OrderStatusAccepted, domain.OrderStatusPartiallyFilled).
		Updates(map[string]interface{}{
			"status":     domain.OrderStatusCancelled,
			"updated_at": time.Now().UTC(),
		})
	if result.RowsAffected == 0 {
		return ErrOrderNotFound
	}
	return result.Error
}

func (r *orderRepoImpl) GetOrderFills(ctx context.Context, orderID uuid.UUID) ([]domain.OrderFill, error) {
	var fills []domain.OrderFill
	err := r.db.WithContext(ctx).Where("order_id = ?", orderID).Order("created_at ASC").Find(&fills).Error
	return fills, err
}

func (r *orderRepoImpl) CreateOrderFill(ctx context.Context, fill *domain.OrderFill) error {
	if fill.ID == uuid.Nil {
		fill.ID = uuid.New()
	}
	fill.CreatedAt = time.Now().UTC()
	return r.db.WithContext(ctx).Create(fill).Error
}

func (r *orderRepoImpl) GetUserTrades(ctx context.Context, userID uuid.UUID, f domain.OrderFilters) ([]domain.OrderFill, error) {
	q := r.db.WithContext(ctx).Where("user_id = ?", userID)
	if f.Symbol != "" {
		q = q.Where("symbol = ?", f.Symbol)
	}
	if f.StartTime != nil {
		q = q.Where("created_at >= ?", *f.StartTime)
	}
	if f.EndTime != nil {
		q = q.Where("created_at <= ?", *f.EndTime)
	}
	limit := f.Limit
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	q = q.Order("created_at DESC").Limit(limit).Offset(f.Offset)

	var fills []domain.OrderFill
	return fills, q.Find(&fills).Error
}

func isDuplicateKey(err error) bool {
	return err != nil && (errors.Is(err, gorm.ErrDuplicatedKey) ||
		containsStr(err.Error(), "duplicate key") || containsStr(err.Error(), "23505"))
}
func containsStr(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
