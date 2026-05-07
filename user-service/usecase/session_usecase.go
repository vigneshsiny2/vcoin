package usecase

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"vcoins/user-service/domain"
	"vcoins/user-service/repository"
)

// SessionUseCase handles device session queries and management.
type SessionUseCase interface {
	ListActiveSessions(ctx context.Context, userID, currentSessionID string) ([]domain.SessionInfo, error)
	RevokeSession(ctx context.Context, userID, sessionID string) error
}

type sessionUseCaseImpl struct {
	sessionRepo repository.SessionRepository
}

func NewSessionUseCase(sessionRepo repository.SessionRepository) SessionUseCase {
	return &sessionUseCaseImpl{sessionRepo: sessionRepo}
}

func (uc *sessionUseCaseImpl) ListActiveSessions(ctx context.Context, userID, currentSessionID string) ([]domain.SessionInfo, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user id: %w", err)
	}

	sessions, err := uc.sessionRepo.GetActiveSessionsByUser(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("get sessions: %w", err)
	}

	result := make([]domain.SessionInfo, len(sessions))
	for i, s := range sessions {
		result[i] = domain.SessionInfo{
			ID:           s.ID.String(),
			DeviceName:   s.DeviceName,
			IPAddress:    s.IPAddress,
			LastActiveAt: s.LastActiveAt,
			CreatedAt:    s.CreatedAt,
			IsCurrent:    s.ID.String() == currentSessionID,
		}
	}
	return result, nil
}

func (uc *sessionUseCaseImpl) RevokeSession(ctx context.Context, userID, sessionID string) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return fmt.Errorf("invalid user id: %w", err)
	}
	sid, err := uuid.Parse(sessionID)
	if err != nil {
		return fmt.Errorf("invalid session id: %w", err)
	}

	// Verify session belongs to user.
	session, err := uc.sessionRepo.GetSessionByID(ctx, sid)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}
	if session.UserID != uid {
		return &authErr{Code: domain.ErrCodeForbidden, Msg: "cannot revoke another user's session"}
	}

	return uc.sessionRepo.RevokeSession(ctx, sid)
}
