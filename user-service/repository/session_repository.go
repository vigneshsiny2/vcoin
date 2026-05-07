package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"vcoins/user-service/domain"
)

var ErrSessionNotFound = errors.New("session not found")

// SessionRepository manages user device sessions in the database.
type SessionRepository interface {
	CreateSession(ctx context.Context, session *domain.UserSession) error
	GetSessionByID(ctx context.Context, id uuid.UUID) (*domain.UserSession, error)
	GetSessionByRefreshHash(ctx context.Context, hash string) (*domain.UserSession, error)
	GetActiveSessionsByUser(ctx context.Context, userID uuid.UUID) ([]domain.UserSession, error)
	RevokeSession(ctx context.Context, id uuid.UUID) error
	RevokeAllUserSessions(ctx context.Context, userID uuid.UUID) error
	UpdateRefreshToken(ctx context.Context, id uuid.UUID, newHash string, newExpiry time.Time) error
	UpdateLastActive(ctx context.Context, id uuid.UUID) error
	DeleteExpiredSessions(ctx context.Context) error
}

type sessionRepoImpl struct{ db *gorm.DB }

func NewSessionRepository(db *gorm.DB) SessionRepository { return &sessionRepoImpl{db: db} }

func (r *sessionRepoImpl) CreateSession(ctx context.Context, session *domain.UserSession) error {
	if session.ID == uuid.Nil {
		session.ID = uuid.New()
	}
	return r.db.WithContext(ctx).Create(session).Error
}

func (r *sessionRepoImpl) GetSessionByID(ctx context.Context, id uuid.UUID) (*domain.UserSession, error) {
	var s domain.UserSession
	err := r.db.WithContext(ctx).Where("id = ? AND is_active = true", id).First(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrSessionNotFound
	}
	return &s, err
}

func (r *sessionRepoImpl) GetSessionByRefreshHash(ctx context.Context, hash string) (*domain.UserSession, error) {
	var s domain.UserSession
	err := r.db.WithContext(ctx).
		Where("refresh_token_hash = ? AND is_active = true AND expires_at > ?", hash, time.Now().UTC()).
		First(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrSessionNotFound
	}
	return &s, err
}

func (r *sessionRepoImpl) GetActiveSessionsByUser(ctx context.Context, userID uuid.UUID) ([]domain.UserSession, error) {
	var sessions []domain.UserSession
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND is_active = true AND expires_at > ?", userID, time.Now().UTC()).
		Order("last_active_at DESC").
		Find(&sessions).Error
	return sessions, err
}

func (r *sessionRepoImpl) RevokeSession(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&domain.UserSession{}).
		Where("id = ?", id).Update("is_active", false).Error
}

func (r *sessionRepoImpl) RevokeAllUserSessions(ctx context.Context, userID uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&domain.UserSession{}).
		Where("user_id = ? AND is_active = true", userID).
		Update("is_active", false).Error
}

func (r *sessionRepoImpl) UpdateRefreshToken(ctx context.Context, id uuid.UUID, newHash string, newExpiry time.Time) error {
	return r.db.WithContext(ctx).Model(&domain.UserSession{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"refresh_token_hash": newHash,
			"expires_at":        newExpiry,
			"last_active_at":    time.Now().UTC(),
		}).Error
}

func (r *sessionRepoImpl) UpdateLastActive(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&domain.UserSession{}).
		Where("id = ?", id).Update("last_active_at", time.Now().UTC()).Error
}

func (r *sessionRepoImpl) DeleteExpiredSessions(ctx context.Context) error {
	return r.db.WithContext(ctx).
		Where("expires_at < ? OR is_active = false", time.Now().UTC()).
		Delete(&domain.UserSession{}).Error
}
