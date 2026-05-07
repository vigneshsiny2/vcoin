package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"vcoins/user-service/domain"
	"vcoins/user-service/middleware"
	"vcoins/user-service/usecase"
)

// AuthHandler exposes user authentication HTTP endpoints.
type AuthHandler struct {
	authUC    usecase.AuthUseCase
	sessionUC usecase.SessionUseCase
}

func NewAuthHandler(authUC usecase.AuthUseCase, sessionUC usecase.SessionUseCase) *AuthHandler {
	return &AuthHandler{authUC: authUC, sessionUC: sessionUC}
}

// RegisterRoutes binds all auth endpoints to the Gin engine.
// authMw is applied to authenticated-only routes.
func (h *AuthHandler) RegisterRoutes(r *gin.Engine, authMw, deviceMw gin.HandlerFunc, loginRL, registerRL, refreshRL, twoFARL gin.HandlerFunc) {
	auth := r.Group("/auth")
	{
		auth.POST("/register", deviceMw, registerRL, h.Register)
		auth.POST("/login", deviceMw, loginRL, h.Login)
		auth.POST("/login/2fa", deviceMw, twoFARL, h.Complete2FALogin)
		auth.POST("/refresh", refreshRL, h.RefreshTokens)
		auth.POST("/logout", authMw, h.Logout)
		auth.POST("/logout-all", authMw, h.LogoutAll)

		// Authenticated-only routes.
		auth.GET("/sessions", authMw, h.ListSessions)
		auth.DELETE("/sessions/:id", authMw, h.RevokeSession)
		auth.POST("/2fa/setup", authMw, h.Setup2FA)
		auth.POST("/2fa/enable", authMw, h.Enable2FA)
		auth.POST("/2fa/disable", authMw, h.Disable2FA)
		auth.POST("/password/change", authMw, h.ChangePassword)
	}
}

// ───────────────────────────────────────────────────────────────────────────
// POST /auth/register
// ───────────────────────────────────────────────────────────────────────────

func (h *AuthHandler) Register(c *gin.Context) {
	var req domain.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, domain.ErrCodeWeakPassword, err.Error())
		return
	}

	device := middleware.GetDeviceInfo(c)
	tokens, err := h.authUC.Register(c.Request.Context(), req, device)
	if err != nil {
		handleAuthError(c, err)
		return
	}

	c.JSON(http.StatusCreated, tokens)
}

// ───────────────────────────────────────────────────────────────────────────
// POST /auth/login
// ───────────────────────────────────────────────────────────────────────────

func (h *AuthHandler) Login(c *gin.Context) {
	var req domain.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, domain.ErrCodeInvalidCredentials, err.Error())
		return
	}

	device := middleware.GetDeviceInfo(c)
	tokens, err := h.authUC.Login(c.Request.Context(), req, device)
	if err != nil {
		// Special case: 2FA required — return partial token with 200.
		if ae, ok := usecase.IsAuthError(err); ok && ae.Code == domain.ErrCode2FARequired {
			c.JSON(http.StatusOK, gin.H{
				"requires_2fa":  true,
				"partial_token": tokens.AccessToken,
				"expires_in":    tokens.ExpiresIn,
			})
			return
		}
		handleAuthError(c, err)
		return
	}

	c.JSON(http.StatusOK, tokens)
}

// ───────────────────────────────────────────────────────────────────────────
// POST /auth/login/2fa
// ───────────────────────────────────────────────────────────────────────────

func (h *AuthHandler) Complete2FALogin(c *gin.Context) {
	var req domain.Complete2FARequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, domain.ErrCodeInvalid2FA, err.Error())
		return
	}

	device := middleware.GetDeviceInfo(c)
	tokens, err := h.authUC.Complete2FALogin(c.Request.Context(), req, device)
	if err != nil {
		handleAuthError(c, err)
		return
	}

	c.JSON(http.StatusOK, tokens)
}

// ───────────────────────────────────────────────────────────────────────────
// POST /auth/refresh
// ───────────────────────────────────────────────────────────────────────────

func (h *AuthHandler) RefreshTokens(c *gin.Context) {
	var req domain.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, domain.ErrCodeTokenInvalid, err.Error())
		return
	}

	deviceID := c.GetHeader("X-Device-ID")
	tokens, err := h.authUC.RefreshTokens(c.Request.Context(), req.RefreshToken, deviceID)
	if err != nil {
		handleAuthError(c, err)
		return
	}

	c.JSON(http.StatusOK, tokens)
}

// ───────────────────────────────────────────────────────────────────────────
// POST /auth/logout
// ───────────────────────────────────────────────────────────────────────────

func (h *AuthHandler) Logout(c *gin.Context) {
	sessionID := getCtxStr(c, middleware.ContextKeySessionID)
	claims := getClaims(c)

	if err := h.authUC.Logout(c.Request.Context(), sessionID, claims); err != nil {
		respondError(c, http.StatusInternalServerError, domain.ErrCodeInternalError, "logout failed")
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "logged out"})
}

// ───────────────────────────────────────────────────────────────────────────
// POST /auth/logout-all
// ───────────────────────────────────────────────────────────────────────────

func (h *AuthHandler) LogoutAll(c *gin.Context) {
	userID := getCtxStr(c, middleware.ContextKeyUserID)
	claims := getClaims(c)

	if err := h.authUC.LogoutAllDevices(c.Request.Context(), userID, claims); err != nil {
		respondError(c, http.StatusInternalServerError, domain.ErrCodeInternalError, "logout-all failed")
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "all sessions revoked"})
}

// ───────────────────────────────────────────────────────────────────────────
// GET /auth/sessions
// ───────────────────────────────────────────────────────────────────────────

func (h *AuthHandler) ListSessions(c *gin.Context) {
	userID := getCtxStr(c, middleware.ContextKeyUserID)
	sessionID := getCtxStr(c, middleware.ContextKeySessionID)

	sessions, err := h.sessionUC.ListActiveSessions(c.Request.Context(), userID, sessionID)
	if err != nil {
		respondError(c, http.StatusInternalServerError, domain.ErrCodeInternalError, "failed to list sessions")
		return
	}
	c.JSON(http.StatusOK, gin.H{"sessions": sessions})
}

// ───────────────────────────────────────────────────────────────────────────
// DELETE /auth/sessions/:id
// ───────────────────────────────────────────────────────────────────────────

func (h *AuthHandler) RevokeSession(c *gin.Context) {
	userID := getCtxStr(c, middleware.ContextKeyUserID)
	targetSessionID := c.Param("id")

	if err := h.sessionUC.RevokeSession(c.Request.Context(), userID, targetSessionID); err != nil {
		handleAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "session revoked"})
}

// ───────────────────────────────────────────────────────────────────────────
// POST /auth/2fa/setup
// ───────────────────────────────────────────────────────────────────────────

func (h *AuthHandler) Setup2FA(c *gin.Context) {
	userID := getCtxStr(c, middleware.ContextKeyUserID)

	resp, err := h.authUC.Setup2FA(c.Request.Context(), userID)
	if err != nil {
		respondError(c, http.StatusInternalServerError, domain.ErrCodeInternalError, "2FA setup failed")
		return
	}
	c.JSON(http.StatusOK, resp)
}

// ───────────────────────────────────────────────────────────────────────────
// POST /auth/2fa/enable
// ───────────────────────────────────────────────────────────────────────────

func (h *AuthHandler) Enable2FA(c *gin.Context) {
	var req domain.Enable2FARequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, domain.ErrCodeInvalid2FA, err.Error())
		return
	}

	userID := getCtxStr(c, middleware.ContextKeyUserID)
	if err := h.authUC.Enable2FA(c.Request.Context(), userID, req.TOTPCode); err != nil {
		handleAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "2FA enabled"})
}

// ───────────────────────────────────────────────────────────────────────────
// POST /auth/2fa/disable
// ───────────────────────────────────────────────────────────────────────────

func (h *AuthHandler) Disable2FA(c *gin.Context) {
	var req domain.Disable2FARequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, domain.ErrCodeInvalid2FA, err.Error())
		return
	}

	userID := getCtxStr(c, middleware.ContextKeyUserID)
	if err := h.authUC.Disable2FA(c.Request.Context(), userID, req.TOTPCode, req.Password); err != nil {
		handleAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "2FA disabled"})
}

// ───────────────────────────────────────────────────────────────────────────
// POST /auth/password/change
// ───────────────────────────────────────────────────────────────────────────

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req domain.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, domain.ErrCodeWeakPassword, err.Error())
		return
	}

	userID := getCtxStr(c, middleware.ContextKeyUserID)
	if err := h.authUC.ChangePassword(c.Request.Context(), userID, req.OldPassword, req.NewPassword); err != nil {
		handleAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "password changed — all sessions revoked"})
}

// ───────────────────────────────────────────────────────────────────────────
// Helpers
// ───────────────────────────────────────────────────────────────────────────

func handleAuthError(c *gin.Context, err error) {
	ae, ok := usecase.IsAuthError(err)
	if !ok {
		respondError(c, http.StatusInternalServerError, domain.ErrCodeInternalError, "an internal error occurred")
		return
	}

	var status int
	switch ae.Code {
	case domain.ErrCodeInvalidCredentials, domain.ErrCodeTokenInvalid, domain.ErrCodeTokenExpired, domain.ErrCodeTokenRevoked:
		status = http.StatusUnauthorized
	case domain.ErrCodeUserFrozen, domain.ErrCodeUserInactive:
		status = http.StatusForbidden
	case domain.ErrCodeEmailTaken, domain.ErrCodeWeakPassword, domain.ErrCodeInvalid2FA, domain.ErrCodeSessionExpired:
		status = http.StatusUnprocessableEntity
	case domain.ErrCodeRateLimited:
		status = http.StatusTooManyRequests
	case domain.ErrCodeForbidden:
		status = http.StatusForbidden
	default:
		status = http.StatusInternalServerError
	}

	respondError(c, status, ae.Code, ae.Msg)
}

func respondError(c *gin.Context, status int, code, msg string) {
	c.JSON(status, gin.H{
		"error": domain.AuthError{Code: code, Message: msg},
	})
}

func getCtxStr(c *gin.Context, key string) string {
	v, _ := c.Get(key)
	s, _ := v.(string)
	return s
}

func getClaims(c *gin.Context) *domain.TokenClaims {
	v, ok := c.Get(middleware.ContextKeyClaims)
	if !ok {
		return nil
	}
	cl, ok := v.(*domain.TokenClaims)
	if !ok {
		return nil
	}
	return cl
}
