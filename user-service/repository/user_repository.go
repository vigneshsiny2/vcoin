package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"vcoins/user-service/domain"
)

var (
	ErrUserNotFound  = errors.New("user not found")
	ErrEmailTaken    = errors.New("email already registered")
)

// UserRepository defines data-access for user records.
type UserRepository interface {
	CreateUser(ctx context.Context, user *domain.User) error
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	UpdatePassword(ctx context.Context, userID uuid.UUID, newHash string) error
	Get2FA(ctx context.Context, userID uuid.UUID) (*domain.User2FA, error)
	Update2FA(ctx context.Context, twoFA *domain.User2FA) error
	Create2FA(ctx context.Context, twoFA *domain.User2FA) error
	FreezeUser(ctx context.Context, userID uuid.UUID, reason string) error
	GetUserByReferralCode(ctx context.Context, code string) (*domain.User, error)
}

type userRepoImpl struct{ db *gorm.DB }

func NewUserRepository(db *gorm.DB) UserRepository { return &userRepoImpl{db: db} }

func (r *userRepoImpl) CreateUser(ctx context.Context, user *domain.User) error {
	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}
	result := r.db.WithContext(ctx).Create(user)
	if result.Error != nil && isDuplicateKey(result.Error) {
		return ErrEmailTaken
	}
	return result.Error
}

func (r *userRepoImpl) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	err := r.db.WithContext(ctx).Where("LOWER(email) = LOWER(?)", email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}
	return &user, err
}

func (r *userRepoImpl) GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	var user domain.User
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}
	return &user, err
}

func (r *userRepoImpl) UpdatePassword(ctx context.Context, userID uuid.UUID, newHash string) error {
	return r.db.WithContext(ctx).Model(&domain.User{}).Where("id = ?", userID).
		Update("password_hash", newHash).Error
}

func (r *userRepoImpl) Get2FA(ctx context.Context, userID uuid.UUID) (*domain.User2FA, error) {
	var twoFA domain.User2FA
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&twoFA).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil // no 2FA configured
	}
	return &twoFA, err
}

func (r *userRepoImpl) Create2FA(ctx context.Context, twoFA *domain.User2FA) error {
	if twoFA.ID == uuid.Nil {
		twoFA.ID = uuid.New()
	}
	return r.db.WithContext(ctx).Create(twoFA).Error
}

func (r *userRepoImpl) Update2FA(ctx context.Context, twoFA *domain.User2FA) error {
	return r.db.WithContext(ctx).Save(twoFA).Error
}

func (r *userRepoImpl) FreezeUser(ctx context.Context, userID uuid.UUID, _ string) error {
	return r.db.WithContext(ctx).Model(&domain.User{}).Where("id = ?", userID).
		Update("is_frozen", true).Error
}

func (r *userRepoImpl) GetUserByReferralCode(ctx context.Context, code string) (*domain.User, error) {
	var user domain.User
	err := r.db.WithContext(ctx).Where("referral_code = ?", code).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}
	return &user, err
}

// isDuplicateKey checks for Postgres unique constraint violation.
func isDuplicateKey(err error) bool {
	return err != nil && (errors.Is(err, gorm.ErrDuplicatedKey) ||
		containsStr(err.Error(), "duplicate key") ||
		containsStr(err.Error(), "23505"))
}

func containsStr(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
