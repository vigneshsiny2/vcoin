package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"vcoins/user-service/domain"
	authjwt "vcoins/user-service/internal/jwt"
)

const (
	ContextKeyUserID    = "userID"
	ContextKeySessionID = "sessionID"
	ContextKeyClaims    = "claims"
	ContextKeyAdminID   = "adminID"
	ContextKeyAdminRole = "adminRole"
)

// AuthRequired validates the user's JWT access token.
func AuthRequired(jwtMgr *authjwt.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := extractBearerToken(c)
		if tokenStr == "" {
			abortWithAuthError(c, http.StatusUnauthorized, domain.ErrCodeTokenInvalid, "missing authorization header")
			return
		}

		claims, err := jwtMgr.ValidateAccessToken(tokenStr)
		if err != nil {
			abortWithAuthError(c, http.StatusUnauthorized, domain.ErrCodeTokenInvalid, "invalid or expired token")
			return
		}

		if claims.TokenType != domain.TokenTypeAccess {
			abortWithAuthError(c, http.StatusUnauthorized, domain.ErrCodeTokenInvalid, "invalid token type")
			return
		}

		// Check if token has been revoked.
		revoked, err := jwtMgr.IsTokenRevoked(c.Request.Context(), claims.TokenID)
		if err != nil || revoked {
			abortWithAuthError(c, http.StatusUnauthorized, domain.ErrCodeTokenRevoked, "token has been revoked")
			return
		}

		c.Set(ContextKeyUserID, claims.UserID)
		c.Set(ContextKeySessionID, claims.SessionID)
		c.Set(ContextKeyClaims, claims)
		c.Next()
	}
}

// AdminAuthRequired validates an admin JWT and extracts admin role.
func AdminAuthRequired(jwtMgr *authjwt.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := extractBearerToken(c)
		if tokenStr == "" {
			abortWithAuthError(c, http.StatusUnauthorized, domain.ErrCodeTokenInvalid, "missing authorization header")
			return
		}

		claims, err := jwtMgr.ValidateAccessToken(tokenStr)
		if err != nil {
			abortWithAuthError(c, http.StatusUnauthorized, domain.ErrCodeTokenInvalid, "invalid or expired admin token")
			return
		}

		if claims.TokenType != domain.TokenTypeAdminAccess {
			abortWithAuthError(c, http.StatusUnauthorized, domain.ErrCodeTokenInvalid, "not an admin token")
			return
		}

		revoked, err := jwtMgr.IsTokenRevoked(c.Request.Context(), claims.TokenID)
		if err != nil || revoked {
			abortWithAuthError(c, http.StatusUnauthorized, domain.ErrCodeTokenRevoked, "token has been revoked")
			return
		}

		c.Set(ContextKeyAdminID, claims.UserID)
		// The role is in the SessionID field for admin tokens (we overload it).
		c.Set(ContextKeyAdminRole, claims.SessionID)
		c.Set(ContextKeyClaims, claims)
		c.Next()
	}
}

// RequireRole is a middleware factory that checks admin role permissions.
func RequireRole(roles ...domain.AdminRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleStr, exists := c.Get(ContextKeyAdminRole)
		if !exists {
			abortWithAuthError(c, http.StatusForbidden, domain.ErrCodeForbidden, "no role in context")
			return
		}
		currentRole := domain.AdminRole(roleStr.(string))
		for _, r := range roles {
			if currentRole == r {
				c.Next()
				return
			}
		}
		abortWithAuthError(c, http.StatusForbidden, domain.ErrCodeForbidden, "insufficient permissions")
	}
}

// extractBearerToken pulls the token from "Authorization: Bearer <token>".
func extractBearerToken(c *gin.Context) string {
	header := c.GetHeader("Authorization")
	if header == "" {
		return ""
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return ""
	}
	return parts[1]
}

func abortWithAuthError(c *gin.Context, status int, code, msg string) {
	c.AbortWithStatusJSON(status, gin.H{
		"error": domain.AuthError{Code: code, Message: msg},
	})
}
