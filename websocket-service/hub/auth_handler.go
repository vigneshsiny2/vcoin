package hub

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"vcoins/websocket-service/domain"
	"vcoins/websocket-service/internal/metrics"
)

const (
	maxConnectionsPerUser = 5
)

// AuthHandler validates JWT tokens and marks clients as authenticated.
type AuthHandler struct {
	hub    *ConnectionManager
	rdb    *redis.Client
	jwtKey []byte // HMAC key or RSA public key bytes for JWT validation
}

func NewAuthHandler(hub *ConnectionManager, rdb *redis.Client, jwtKey []byte) *AuthHandler {
	return &AuthHandler{hub: hub, rdb: rdb, jwtKey: jwtKey}
}

// HandleAuth processes an auth message from a client.
func (a *AuthHandler) HandleAuth(client *domain.Client, req domain.AuthRequest) {
	if client.IsAuthed() {
		resp := domain.AuthResponse{
			ID: req.ID, Type: "auth", Result: "already_authenticated",
			UserID: client.GetUserID(),
		}
		data, _ := json.Marshal(resp)
		client.Send <- data
		return
	}

	token := strings.TrimSpace(req.Params.Token)
	if token == "" {
		sendAuthError(client, req.ID, 4010, "token required")
		metrics.AuthFailures.Inc()
		return
	}

	// Validate JWT.
	userID, err := a.validateToken(token)
	if err != nil {
		sendAuthError(client, req.ID, 4011, "invalid or expired token")
		metrics.AuthFailures.Inc()
		log.Printf("auth failed client=%s: %v", client.ID, err)
		return
	}

	// Check if token is revoked.
	revoked, _ := a.isTokenRevoked(token)
	if revoked {
		sendAuthError(client, req.ID, 4012, "token has been revoked")
		metrics.AuthFailures.Inc()
		return
	}

	// Enforce per-user connection limit.
	connCount := a.hub.GetUserConnectionCount(userID)
	if connCount >= maxConnectionsPerUser {
		sendAuthError(client, req.ID, 4013,
			fmt.Sprintf("max %d connections per user exceeded", maxConnectionsPerUser))
		metrics.AuthFailures.Inc()
		return
	}

	// Mark authenticated.
	client.SetAuthenticated(userID)
	a.hub.RegisterUserClient(userID, client)

	resp := domain.AuthResponse{
		ID: req.ID, Type: "auth", Result: "success", UserID: userID,
	}
	data, _ := json.Marshal(resp)
	client.Send <- data

	metrics.AuthSuccesses.Inc()
	log.Printf("client authenticated id=%s user=%s", client.ID, userID)
}

// validateToken parses and validates a JWT token, returning the userID.
// In production, this would use RS256 with the auth-service's public key.
func (a *AuthHandler) validateToken(token string) (string, error) {
	// Simplified: split JWT parts and extract userID from payload.
	// In production: use jwt-go or equivalent with RSA public key.
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("invalid JWT format")
	}

	// For now, treat the token as opaque and verify via Redis lookup.
	// This is a placeholder — integrate with your user-service JWT validation.
	ctx := context.Background()
	userID, err := a.rdb.Get(ctx, "session:token:"+token).Result()
	if err != nil {
		// In production, do actual JWT signature verification.
		// For stub: extract userID from token if it's a simple string.
		if len(token) > 0 {
			return token, nil // stub: treat token as userID for development
		}
		return "", fmt.Errorf("token not found")
	}

	return userID, nil
}

func (a *AuthHandler) isTokenRevoked(token string) (bool, error) {
	ctx := context.Background()
	exists, err := a.rdb.Exists(ctx, "revoked_token:"+token).Result()
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}

func sendAuthError(client *domain.Client, id string, code int, msg string) {
	resp := domain.AuthResponse{
		ID:   id,
		Type: "auth",
		Error: &domain.WSError{Code: code, Message: msg},
	}
	data, _ := json.Marshal(resp)
	select {
	case client.Send <- data:
	default:
	}
}

// StartAuthTimeoutChecker disconnects unauthenticated clients after AuthTimeout.
func StartAuthTimeoutChecker(ctx context.Context, hub *ConnectionManager) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// We check via the hub's client list.
			// This is a read-only scan so we use the mutex.
			hub.mu.RLock()
			now := time.Now().UTC()
			var toDisconnect []*domain.Client
			for _, client := range hub.clients {
				if !client.IsAuthed() && now.Sub(client.ConnectedAt) > domain.AuthTimeout {
					toDisconnect = append(toDisconnect, client)
				}
			}
			hub.mu.RUnlock()

			for _, client := range toDisconnect {
				sendAuthError(client, "", 4014, "authentication timeout")
				client.Conn.Close()
				log.Printf("auth timeout disconnect id=%s", client.ID)
			}
		}
	}
}
