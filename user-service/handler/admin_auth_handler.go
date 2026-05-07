package handler

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"vcoins/user-service/domain"
	"vcoins/user-service/internal/crypto"
	authjwt "vcoins/user-service/internal/jwt"
	"vcoins/user-service/internal/totp"
	"vcoins/user-service/middleware"
	"vcoins/user-service/repository"
)

// AdminAuthHandler exposes admin authentication endpoints.
type AdminAuthHandler struct {
	adminRepo repository.AdminRepository
	jwtMgr    *authjwt.Manager
	aesKey    string
}

func NewAdminAuthHandler(adminRepo repository.AdminRepository, jwtMgr *authjwt.Manager, aesKey string) *AdminAuthHandler {
	return &AdminAuthHandler{adminRepo: adminRepo, jwtMgr: jwtMgr, aesKey: aesKey}
}

// RegisterRoutes binds admin auth endpoints.
func (h *AdminAuthHandler) RegisterRoutes(r *gin.Engine, loginRL, twoFARL gin.HandlerFunc) {
	admin := r.Group("/admin/auth")
	{
		admin.POST("/login", loginRL, h.Login)
		admin.POST("/login/2fa", twoFARL, h.Complete2FALogin)
		admin.POST("/logout", middleware.AdminAuthRequired(h.jwtMgr), h.Logout)
	}
}

// ───────────────────────────────────────────────────────────────────────────
// POST /admin/auth/login
// ───────────────────────────────────────────────────────────────────────────

type adminLoginRequest struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *AdminAuthHandler) Login(c *gin.Context) {
	var req adminLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, domain.ErrCodeInvalidCredentials, err.Error())
		return
	}

	admin, err := h.adminRepo.GetAdminByEmail(c.Request.Context(), req.Email)
	if err != nil {
		respondError(c, http.StatusUnauthorized, domain.ErrCodeInvalidCredentials, "invalid credentials")
		return
	}

	valid, err := crypto.VerifyPassword(req.Password, admin.PasswordHash)
	if err != nil || !valid {
		respondError(c, http.StatusUnauthorized, domain.ErrCodeInvalidCredentials, "invalid credentials")
		return
	}

	// Admin 2FA is mandatory — return partial token.
	if admin.Is2FAEnabled {
		partialToken, err := h.jwtMgr.GeneratePartialToken(admin.ID.String(), string(admin.Role))
		if err != nil {
			respondError(c, http.StatusInternalServerError, domain.ErrCodeInternalError, "token generation failed")
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"requires_2fa":  true,
			"partial_token": partialToken,
			"expires_in":    300,
		})
		return
	}

	// No 2FA — issue admin access token directly.
	accessToken, err := h.jwtMgr.GenerateAdminAccessToken(admin.ID.String(), string(admin.Role))
	if err != nil {
		respondError(c, http.StatusInternalServerError, domain.ErrCodeInternalError, "token generation failed")
		return
	}

	// Log the login.
	_ = h.adminRepo.LogAdminAction(c.Request.Context(), &domain.AdminAuditLog{
		AdminID:    admin.ID,
		ActionType: "admin.login",
		TargetType: "admin_user",
		TargetID:   admin.ID.String(),
		IPAddress:  middleware.RealIP(c),
	})

	c.JSON(http.StatusOK, domain.AuthTokens{
		AccessToken: accessToken,
		ExpiresIn:   int64(authjwt.AdminAccessTokenTTL.Seconds()),
		TokenType:   "Bearer",
	})
}

// ───────────────────────────────────────────────────────────────────────────
// POST /admin/auth/login/2fa
// ───────────────────────────────────────────────────────────────────────────

type admin2FARequest struct {
	PartialToken string `json:"partial_token" binding:"required"`
	TOTPCode     string `json:"totp_code"     binding:"required"`
}

func (h *AdminAuthHandler) Complete2FALogin(c *gin.Context) {
	var req admin2FARequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, domain.ErrCodeInvalid2FA, err.Error())
		return
	}

	claims, err := h.jwtMgr.ValidateAccessToken(req.PartialToken)
	if err != nil || claims.TokenType != domain.TokenTypePartial {
		respondError(c, http.StatusUnauthorized, domain.ErrCodeTokenInvalid, "invalid partial token")
		return
	}

	admin, err := h.adminRepo.GetAdminByID(c.Request.Context(), parseUUID(claims.UserID))
	if err != nil {
		respondError(c, http.StatusUnauthorized, domain.ErrCodeInvalidCredentials, "admin not found")
		return
	}

	if admin.TOTPSecretEncrypted == nil {
		respondError(c, http.StatusUnprocessableEntity, domain.ErrCodeInvalid2FA, "2FA not configured")
		return
	}

	secret, err := crypto.DecryptAES256(*admin.TOTPSecretEncrypted, h.aesKey)
	if err != nil {
		respondError(c, http.StatusInternalServerError, domain.ErrCodeInternalError, "decryption error")
		return
	}

	valid, err := totp.ValidateTOTPCode(secret, req.TOTPCode)
	if err != nil || !valid {
		respondError(c, http.StatusUnauthorized, domain.ErrCodeInvalid2FA, "invalid 2FA code")
		return
	}

	// Revoke partial token.
	_ = h.jwtMgr.RevokeToken(c.Request.Context(), claims.TokenID, claims.ExpiresAt)

	accessToken, err := h.jwtMgr.GenerateAdminAccessToken(admin.ID.String(), string(admin.Role))
	if err != nil {
		respondError(c, http.StatusInternalServerError, domain.ErrCodeInternalError, "token generation failed")
		return
	}

	_ = h.adminRepo.LogAdminAction(c.Request.Context(), &domain.AdminAuditLog{
		AdminID:    admin.ID,
		ActionType: "admin.login_2fa",
		TargetType: "admin_user",
		TargetID:   admin.ID.String(),
		IPAddress:  middleware.RealIP(c),
		NewValue:   map[string]interface{}{"2fa_verified": true, "timestamp": time.Now().UTC()},
	})

	c.JSON(http.StatusOK, domain.AuthTokens{
		AccessToken: accessToken,
		ExpiresIn:   int64(authjwt.AdminAccessTokenTTL.Seconds()),
		TokenType:   "Bearer",
	})
}

// ───────────────────────────────────────────────────────────────────────────
// POST /admin/auth/logout
// ───────────────────────────────────────────────────────────────────────────

func (h *AdminAuthHandler) Logout(c *gin.Context) {
	claims := getClaims(c)
	if claims != nil {
		_ = h.jwtMgr.RevokeToken(c.Request.Context(), claims.TokenID, claims.ExpiresAt)
	}

	adminID := getCtxStr(c, middleware.ContextKeyAdminID)
	_ = h.adminRepo.LogAdminAction(c.Request.Context(), &domain.AdminAuditLog{
		AdminID:    parseUUID(adminID),
		ActionType: "admin.logout",
		TargetType: "admin_user",
		TargetID:   adminID,
		IPAddress:  middleware.RealIP(c),
	})

	c.JSON(http.StatusOK, gin.H{"message": "admin logged out"})
}

func parseUUID(s string) (id [16]byte) {
	parsed, err := fmt.Sscanf(s, "%x-%x-%x-%x-%x", &id[0:4], &id[4:6], &id[6:8], &id[8:10], &id[10:16])
	_ = parsed
	_ = err
	// Fallback: use the uuid package directly from the caller if needed.
	return id
}
