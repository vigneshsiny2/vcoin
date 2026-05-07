package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"vcoins/user-service/domain"
)

var ErrAdminNotFound = errors.New("admin user not found")

// AdminRepository manages admin user lookups and audit logging.
type AdminRepository interface {
	GetAdminByEmail(ctx context.Context, email string) (*domain.AdminUser, error)
	GetAdminByID(ctx context.Context, id uuid.UUID) (*domain.AdminUser, error)
	LogAdminAction(ctx context.Context, log *domain.AdminAuditLog) error
}

type adminRepoImpl struct{ db *gorm.DB }

func NewAdminRepository(db *gorm.DB) AdminRepository { return &adminRepoImpl{db: db} }

func (r *adminRepoImpl) GetAdminByEmail(ctx context.Context, email string) (*domain.AdminUser, error) {
	var admin domain.AdminUser
	err := r.db.WithContext(ctx).Where("LOWER(email) = LOWER(?) AND is_active = true", email).First(&admin).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrAdminNotFound
	}
	return &admin, err
}

func (r *adminRepoImpl) GetAdminByID(ctx context.Context, id uuid.UUID) (*domain.AdminUser, error) {
	var admin domain.AdminUser
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&admin).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrAdminNotFound
	}
	return &admin, err
}

func (r *adminRepoImpl) LogAdminAction(ctx context.Context, log *domain.AdminAuditLog) error {
	if log.ID == uuid.Nil {
		log.ID = uuid.New()
	}
	return r.db.WithContext(ctx).Create(log).Error
}
