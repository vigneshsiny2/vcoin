package jwt

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"vcoins/user-service/domain"
)

const (
	AccessTokenTTL      = 15 * time.Minute
	RefreshTokenTTL     = 7 * 24 * time.Hour
	AdminAccessTokenTTL = 15 * time.Minute
	PartialTokenTTL     = 5 * time.Minute // pre-2FA completion
	revokedKeyPrefix    = "auth:revoked:"
)

// Manager handles all JWT and opaque token operations using RS256.
type Manager struct {
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
	rdb        *redis.Client
	issuer     string
}

// NewManager creates a JWT manager with the given RSA key pair and Redis client.
func NewManager(privateKey *rsa.PrivateKey, publicKey *rsa.PublicKey, rdb *redis.Client) *Manager {
	return &Manager{
		privateKey: privateKey,
		publicKey:  publicKey,
		rdb:        rdb,
		issuer:     "vcoins-auth",
	}
}

// ───────────────────────────────────────────────────────────────────────────
// Key Management
// ───────────────────────────────────────────────────────────────────────────

// GenerateKeyPair creates a fresh RSA-2048 key pair (for dev/test only).
func GenerateKeyPair() (*rsa.PrivateKey, *rsa.PublicKey, error) {
	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, nil, fmt.Errorf("generate RSA key: %w", err)
	}
	return privKey, &privKey.PublicKey, nil
}

// LoadKeysFromFiles loads PEM-encoded RSA keys from disk.
func LoadKeysFromFiles(privatePath, publicPath string) (*rsa.PrivateKey, *rsa.PublicKey, error) {
	privBytes, err := os.ReadFile(privatePath)
	if err != nil {
		return nil, nil, fmt.Errorf("read private key file: %w", err)
	}
	block, _ := pem.Decode(privBytes)
	if block == nil {
		return nil, nil, fmt.Errorf("failed to decode private key PEM")
	}
	privKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		// Try PKCS1 as fallback.
		pk, err2 := x509.ParsePKCS1PrivateKey(block.Bytes)
		if err2 != nil {
			return nil, nil, fmt.Errorf("parse private key (PKCS8: %v, PKCS1: %v)", err, err2)
		}
		privKey = pk
	}
	rsaPriv, ok := privKey.(*rsa.PrivateKey)
	if !ok {
		return nil, nil, fmt.Errorf("private key is not RSA")
	}

	pubBytes, err := os.ReadFile(publicPath)
	if err != nil {
		return nil, nil, fmt.Errorf("read public key file: %w", err)
	}
	pubBlock, _ := pem.Decode(pubBytes)
	if pubBlock == nil {
		return nil, nil, fmt.Errorf("failed to decode public key PEM")
	}
	pubKeyParsed, err := x509.ParsePKIXPublicKey(pubBlock.Bytes)
	if err != nil {
		return nil, nil, fmt.Errorf("parse public key: %w", err)
	}
	rsaPub, ok := pubKeyParsed.(*rsa.PublicKey)
	if !ok {
		return nil, nil, fmt.Errorf("public key is not RSA")
	}

	return rsaPriv, rsaPub, nil
}

// ───────────────────────────────────────────────────────────────────────────
// Access Token (JWT signed with RS256)
// ───────────────────────────────────────────────────────────────────────────

type customClaims struct {
	jwt.RegisteredClaims
	UserID    string           `json:"uid"`
	SessionID string           `json:"sid"`
	TokenType domain.TokenType `json:"typ"`
	Role      string           `json:"role,omitempty"` // admin tokens only
}

// GenerateAccessToken creates a short-lived JWT for a user.
func (m *Manager) GenerateAccessToken(userID, sessionID string) (string, error) {
	return m.generateJWT(userID, sessionID, domain.TokenTypeAccess, "", AccessTokenTTL)
}

// GeneratePartialToken creates a very short-lived JWT that signals 2FA is pending.
func (m *Manager) GeneratePartialToken(userID, sessionID string) (string, error) {
	return m.generateJWT(userID, sessionID, domain.TokenTypePartial, "", PartialTokenTTL)
}

// GenerateAdminAccessToken creates a JWT for an admin user with role embedded.
func (m *Manager) GenerateAdminAccessToken(adminID, role string) (string, error) {
	return m.generateJWT(adminID, "", domain.TokenTypeAdminAccess, role, AdminAccessTokenTTL)
}

func (m *Manager) generateJWT(userID, sessionID string, tokenType domain.TokenType, role string, ttl time.Duration) (string, error) {
	now := time.Now().UTC()
	tokenID := uuid.New().String()

	claims := customClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        tokenID,
			Issuer:    m.issuer,
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
		UserID:    userID,
		SessionID: sessionID,
		TokenType: tokenType,
		Role:      role,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	signed, err := token.SignedString(m.privateKey)
	if err != nil {
		return "", fmt.Errorf("sign JWT: %w", err)
	}
	return signed, nil
}

// ───────────────────────────────────────────────────────────────────────────
// Validate Access Token
// ───────────────────────────────────────────────────────────────────────────

// ValidateAccessToken verifies signatures, expiry, and returns parsed claims.
func (m *Manager) ValidateAccessToken(tokenString string) (*domain.TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &customClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return m.publicKey, nil
	})
	if err != nil {
		return nil, fmt.Errorf("parse JWT: %w", err)
	}

	claims, ok := token.Claims.(*customClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	return &domain.TokenClaims{
		UserID:    claims.UserID,
		SessionID: claims.SessionID,
		TokenType: claims.TokenType,
		TokenID:   claims.ID,
		IssuedAt:  claims.IssuedAt.Time,
		ExpiresAt: claims.ExpiresAt.Time,
	}, nil
}

// ───────────────────────────────────────────────────────────────────────────
// Opaque Refresh Token (random bytes, not JWT)
// ───────────────────────────────────────────────────────────────────────────

// GenerateRefreshToken creates a cryptographically random 64-byte opaque token.
func GenerateRefreshToken() (string, error) {
	b := make([]byte, 64)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate random bytes: %w", err)
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// ───────────────────────────────────────────────────────────────────────────
// Token Revocation (Redis blacklist)
// ───────────────────────────────────────────────────────────────────────────

// RevokeToken stores the token ID in Redis until it would have expired anyway.
func (m *Manager) RevokeToken(ctx context.Context, tokenID string, expiresAt time.Time) error {
	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		return nil // already expired, nothing to blacklist
	}
	return m.rdb.Set(ctx, revokedKeyPrefix+tokenID, "1", ttl).Err()
}

// IsTokenRevoked checks if a token ID has been blacklisted.
func (m *Manager) IsTokenRevoked(ctx context.Context, tokenID string) (bool, error) {
	val, err := m.rdb.Get(ctx, revokedKeyPrefix+tokenID).Result()
	if err == redis.Nil {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("redis check revoked: %w", err)
	}
	return val == "1", nil
}
