package usecase

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"time"
	"unicode"

	"github.com/google/uuid"

	"vcoins/user-service/domain"
	"vcoins/user-service/events"
	"vcoins/user-service/internal/crypto"
	authjwt "vcoins/user-service/internal/jwt"
	"vcoins/user-service/internal/totp"
	"vcoins/user-service/repository"
)

// AuthUseCase defines the core authentication business operations.
type AuthUseCase interface {
	Register(ctx context.Context, req domain.RegisterRequest, device domain.DeviceInfo) (*domain.AuthTokens, error)
	Login(ctx context.Context, req domain.LoginRequest, device domain.DeviceInfo) (*domain.AuthTokens, error)
	Complete2FALogin(ctx context.Context, req domain.Complete2FARequest, device domain.DeviceInfo) (*domain.AuthTokens, error)
	RefreshTokens(ctx context.Context, refreshToken, deviceID string) (*domain.AuthTokens, error)
	Logout(ctx context.Context, sessionID string, claims *domain.TokenClaims) error
	LogoutAllDevices(ctx context.Context, userID string, claims *domain.TokenClaims) error
	Setup2FA(ctx context.Context, userID string) (*domain.Setup2FAResponse, error)
	Enable2FA(ctx context.Context, userID, totpCode string) error
	Disable2FA(ctx context.Context, userID, totpCode, password string) error
	ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error
}

type authUseCaseImpl struct {
	userRepo    repository.UserRepository
	sessionRepo repository.SessionRepository
	jwtMgr      *authjwt.Manager
	publisher   events.AuthEventPublisher
	aesKey      string // base64-encoded AES-256 key for TOTP secret encryption
}

func NewAuthUseCase(
	userRepo repository.UserRepository,
	sessionRepo repository.SessionRepository,
	jwtMgr *authjwt.Manager,
	publisher events.AuthEventPublisher,
	aesKey string,
) AuthUseCase {
	return &authUseCaseImpl{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		jwtMgr:      jwtMgr,
		publisher:   publisher,
		aesKey:      aesKey,
	}
}

// ───────────────────────────────────────────────────────────────────────────
// Register
// ───────────────────────────────────────────────────────────────────────────

func (uc *authUseCaseImpl) Register(ctx context.Context, req domain.RegisterRequest, device domain.DeviceInfo) (*domain.AuthTokens, error) {
	// 1. Validate email format.
	if !isValidEmail(req.Email) {
		return nil, &authErr{Code: domain.ErrCodeWeakPassword, Msg: "invalid email format"}
	}

	// 2. Validate password strength.
	if err := validatePasswordStrength(req.Password); err != nil {
		return nil, &authErr{Code: domain.ErrCodeWeakPassword, Msg: err.Error()}
	}

	// 3. Check email not taken.
	_, err := uc.userRepo.GetUserByEmail(ctx, req.Email)
	if err == nil {
		return nil, &authErr{Code: domain.ErrCodeEmailTaken, Msg: "email already registered"}
	}
	if !errors.Is(err, repository.ErrUserNotFound) {
		return nil, fmt.Errorf("check email: %w", err)
	}

	// 4. Hash password with Argon2id.
	hash, err := crypto.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	// 5. Generate referral code.
	refCode, err := generateReferralCode()
	if err != nil {
		return nil, fmt.Errorf("generate referral: %w", err)
	}

	// 6. Resolve referrer.
	var referredBy *uuid.UUID
	if req.ReferralCode != nil && *req.ReferralCode != "" {
		referrer, err := uc.userRepo.GetUserByReferralCode(ctx, *req.ReferralCode)
		if err == nil {
			referredBy = &referrer.ID
		}
		// Silently ignore invalid referral codes — don't block registration.
	}

	// 7. Create user.
	user := &domain.User{
		ID:           uuid.New(),
		Email:        req.Email,
		Phone:        req.Phone,
		PasswordHash: hash,
		KYCStatus:    domain.KYCStatusPending,
		IsActive:     true,
		IsFrozen:     false,
		ReferralCode: refCode,
		ReferredBy:   referredBy,
	}
	if err := uc.userRepo.CreateUser(ctx, user); err != nil {
		if errors.Is(err, repository.ErrEmailTaken) {
			return nil, &authErr{Code: domain.ErrCodeEmailTaken, Msg: "email already registered"}
		}
		return nil, fmt.Errorf("create user: %w", err)
	}

	// 8. Issue tokens + create session.
	tokens, err := uc.issueTokensAndCreateSession(ctx, user.ID, device)
	if err != nil {
		return nil, err
	}

	// 9. Publish event (fire-and-forget).
	var refBy string
	if referredBy != nil {
		refBy = referredBy.String()
	}
	_ = uc.publisher.PublishUserRegistered(ctx, events.UserRegistered{
		UserID:     user.ID.String(),
		Email:      user.Email,
		ReferredBy: refBy,
		CreatedAt:  user.CreatedAt,
	})

	return tokens, nil
}

// ───────────────────────────────────────────────────────────────────────────
// Login
// ───────────────────────────────────────────────────────────────────────────

func (uc *authUseCaseImpl) Login(ctx context.Context, req domain.LoginRequest, device domain.DeviceInfo) (*domain.AuthTokens, error) {
	// 1. Fetch user.
	user, err := uc.userRepo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, &authErr{Code: domain.ErrCodeInvalidCredentials, Msg: "invalid email or password"}
		}
		return nil, fmt.Errorf("get user: %w", err)
	}

	// 2. Check frozen / inactive.
	if user.IsFrozen {
		return nil, &authErr{Code: domain.ErrCodeUserFrozen, Msg: "account is frozen"}
	}
	if !user.IsActive {
		return nil, &authErr{Code: domain.ErrCodeUserInactive, Msg: "account is inactive"}
	}

	// 3. Verify password.
	valid, err := crypto.VerifyPassword(req.Password, user.PasswordHash)
	if err != nil || !valid {
		return nil, &authErr{Code: domain.ErrCodeInvalidCredentials, Msg: "invalid email or password"}
	}

	// 4. Check 2FA.
	twoFA, err := uc.userRepo.Get2FA(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("get 2fa: %w", err)
	}
	if twoFA != nil && twoFA.IsEnabled {
		// Return partial token — client must complete 2FA.
		partialToken, err := uc.jwtMgr.GeneratePartialToken(user.ID.String(), "")
		if err != nil {
			return nil, fmt.Errorf("generate partial token: %w", err)
		}
		return &domain.AuthTokens{
			AccessToken: partialToken,
			TokenType:   "Bearer",
			ExpiresIn:   300, // 5 minutes to complete 2FA
		}, &authErr{Code: domain.ErrCode2FARequired, Msg: "2FA verification required"}
	}

	// 5. No 2FA — issue full tokens.
	tokens, err := uc.issueTokensAndCreateSession(ctx, user.ID, device)
	if err != nil {
		return nil, err
	}

	// 6. Publish login event.
	_ = uc.publisher.PublishUserLoggedIn(ctx, events.UserLoggedIn{
		UserID:    user.ID.String(),
		DeviceID:  device.DeviceID,
		IPAddress: device.IPAddress,
		Timestamp: time.Now().UTC(),
	})

	// 7. Suspicious login detection.
	go uc.detectSuspiciousLogin(context.Background(), user.ID, device)

	return tokens, nil
}

// ───────────────────────────────────────────────────────────────────────────
// Complete2FALogin
// ───────────────────────────────────────────────────────────────────────────

func (uc *authUseCaseImpl) Complete2FALogin(ctx context.Context, req domain.Complete2FARequest, device domain.DeviceInfo) (*domain.AuthTokens, error) {
	// 1. Validate partial token.
	claims, err := uc.jwtMgr.ValidateAccessToken(req.PartialToken)
	if err != nil {
		return nil, &authErr{Code: domain.ErrCodeTokenInvalid, Msg: "invalid or expired partial token"}
	}
	if claims.TokenType != domain.TokenTypePartial {
		return nil, &authErr{Code: domain.ErrCodeTokenInvalid, Msg: "not a partial token"}
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return nil, &authErr{Code: domain.ErrCodeTokenInvalid, Msg: "invalid user ID in token"}
	}

	// 2. Get user 2FA record.
	twoFA, err := uc.userRepo.Get2FA(ctx, userID)
	if err != nil || twoFA == nil || !twoFA.IsEnabled {
		return nil, &authErr{Code: domain.ErrCodeInvalid2FA, Msg: "2FA not enabled"}
	}

	// 3. Decrypt TOTP secret.
	secret, err := crypto.DecryptAES256(twoFA.SecretEncrypted, uc.aesKey)
	if err != nil {
		return nil, fmt.Errorf("decrypt 2fa secret: %w", err)
	}

	// 4. Validate TOTP code or backup code.
	if req.TOTPCode != "" {
		valid, err := totp.ValidateTOTPCode(secret, req.TOTPCode)
		if err != nil || !valid {
			return nil, &authErr{Code: domain.ErrCodeInvalid2FA, Msg: "invalid 2FA code"}
		}
	} else if req.BackupCode != "" {
		valid, updatedCodes, err := totp.ValidateBackupCode(req.BackupCode, twoFA.BackupCodesHash)
		if err != nil || !valid {
			return nil, &authErr{Code: domain.ErrCodeInvalid2FA, Msg: "invalid backup code"}
		}
		// Update backup codes (remove used one).
		twoFA.BackupCodesHash = updatedCodes
		if err := uc.userRepo.Update2FA(ctx, twoFA); err != nil {
			return nil, fmt.Errorf("update backup codes: %w", err)
		}
	} else {
		return nil, &authErr{Code: domain.ErrCodeInvalid2FA, Msg: "TOTP code or backup code required"}
	}

	// 5. Revoke partial token.
	_ = uc.jwtMgr.RevokeToken(ctx, claims.TokenID, claims.ExpiresAt)

	// 6. Issue full tokens.
	tokens, err := uc.issueTokensAndCreateSession(ctx, userID, device)
	if err != nil {
		return nil, err
	}

	_ = uc.publisher.PublishUserLoggedIn(ctx, events.UserLoggedIn{
		UserID:    userID.String(),
		DeviceID:  device.DeviceID,
		IPAddress: device.IPAddress,
		Timestamp: time.Now().UTC(),
	})

	return tokens, nil
}

// ───────────────────────────────────────────────────────────────────────────
// RefreshTokens
// ───────────────────────────────────────────────────────────────────────────

func (uc *authUseCaseImpl) RefreshTokens(ctx context.Context, refreshToken, deviceID string) (*domain.AuthTokens, error) {
	// 1. Hash incoming refresh token.
	hash := crypto.HashToken(refreshToken)

	// 2. Look up session by hash.
	session, err := uc.sessionRepo.GetSessionByRefreshHash(ctx, hash)
	if err != nil {
		if errors.Is(err, repository.ErrSessionNotFound) {
			return nil, &authErr{Code: domain.ErrCodeSessionExpired, Msg: "invalid or expired refresh token"}
		}
		return nil, fmt.Errorf("get session: %w", err)
	}

	// 3. Verify session is active and not expired.
	if !session.IsActive || time.Now().UTC().After(session.ExpiresAt) {
		return nil, &authErr{Code: domain.ErrCodeSessionExpired, Msg: "session expired"}
	}

	// 4. Rotate refresh token — generate new one, invalidate old.
	newRefreshToken, err := authjwt.GenerateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("generate new refresh: %w", err)
	}
	newHash := crypto.HashToken(newRefreshToken)
	newExpiry := time.Now().UTC().Add(authjwt.RefreshTokenTTL)

	if err := uc.sessionRepo.UpdateRefreshToken(ctx, session.ID, newHash, newExpiry); err != nil {
		return nil, fmt.Errorf("rotate refresh token: %w", err)
	}

	// 5. Issue new access token.
	accessToken, err := uc.jwtMgr.GenerateAccessToken(session.UserID.String(), session.ID.String())
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	return &domain.AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    int64(authjwt.AccessTokenTTL.Seconds()),
		TokenType:    "Bearer",
	}, nil
}

// ───────────────────────────────────────────────────────────────────────────
// Logout / LogoutAllDevices
// ───────────────────────────────────────────────────────────────────────────

func (uc *authUseCaseImpl) Logout(ctx context.Context, sessionID string, claims *domain.TokenClaims) error {
	sid, err := uuid.Parse(sessionID)
	if err != nil {
		return fmt.Errorf("invalid session id: %w", err)
	}
	if err := uc.sessionRepo.RevokeSession(ctx, sid); err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	// Blacklist the access token for its remaining TTL.
	if claims != nil {
		_ = uc.jwtMgr.RevokeToken(ctx, claims.TokenID, claims.ExpiresAt)
	}
	return nil
}

func (uc *authUseCaseImpl) LogoutAllDevices(ctx context.Context, userID string, claims *domain.TokenClaims) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return fmt.Errorf("invalid user id: %w", err)
	}
	if err := uc.sessionRepo.RevokeAllUserSessions(ctx, uid); err != nil {
		return fmt.Errorf("revoke all sessions: %w", err)
	}
	if claims != nil {
		_ = uc.jwtMgr.RevokeToken(ctx, claims.TokenID, claims.ExpiresAt)
	}
	return nil
}

// ───────────────────────────────────────────────────────────────────────────
// 2FA Management
// ───────────────────────────────────────────────────────────────────────────

func (uc *authUseCaseImpl) Setup2FA(ctx context.Context, userID string) (*domain.Setup2FAResponse, error) {
	uid, _ := uuid.Parse(userID)
	user, err := uc.userRepo.GetUserByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}

	// Generate TOTP secret.
	setup, err := totp.GenerateTOTPSecret(user.Email)
	if err != nil {
		return nil, fmt.Errorf("generate totp: %w", err)
	}

	// Encrypt secret for storage.
	encrypted, err := crypto.EncryptAES256(setup.Secret, uc.aesKey)
	if err != nil {
		return nil, fmt.Errorf("encrypt secret: %w", err)
	}

	// Check if 2FA record exists.
	existing, _ := uc.userRepo.Get2FA(ctx, uid)
	if existing != nil {
		existing.SecretEncrypted = encrypted
		existing.IsEnabled = false // not enabled until verified
		existing.BackupCodesHash = totp.HashBackupCodes(setup.BackupCodes)
		if err := uc.userRepo.Update2FA(ctx, existing); err != nil {
			return nil, fmt.Errorf("update 2fa: %w", err)
		}
	} else {
		twoFA := &domain.User2FA{
			UserID:          uid,
			Method:          domain.TwoFAMethodTOTP,
			SecretEncrypted: encrypted,
			IsEnabled:       false,
			BackupCodesHash: totp.HashBackupCodes(setup.BackupCodes),
		}
		if err := uc.userRepo.Create2FA(ctx, twoFA); err != nil {
			return nil, fmt.Errorf("create 2fa: %w", err)
		}
	}

	return &domain.Setup2FAResponse{
		Secret:      setup.Secret,
		QRCodeURL:   setup.QRCodeURL,
		BackupCodes: setup.BackupCodes,
	}, nil
}

func (uc *authUseCaseImpl) Enable2FA(ctx context.Context, userID, totpCode string) error {
	uid, _ := uuid.Parse(userID)
	twoFA, err := uc.userRepo.Get2FA(ctx, uid)
	if err != nil || twoFA == nil {
		return fmt.Errorf("2FA not set up — call Setup2FA first")
	}

	secret, err := crypto.DecryptAES256(twoFA.SecretEncrypted, uc.aesKey)
	if err != nil {
		return fmt.Errorf("decrypt secret: %w", err)
	}

	valid, err := totp.ValidateTOTPCode(secret, totpCode)
	if err != nil || !valid {
		return &authErr{Code: domain.ErrCodeInvalid2FA, Msg: "invalid TOTP code"}
	}

	twoFA.IsEnabled = true
	if err := uc.userRepo.Update2FA(ctx, twoFA); err != nil {
		return fmt.Errorf("enable 2fa: %w", err)
	}

	_ = uc.publisher.PublishUser2FAEnabled(ctx, events.User2FAEnabled{
		UserID:    userID,
		Timestamp: time.Now().UTC(),
	})
	return nil
}

func (uc *authUseCaseImpl) Disable2FA(ctx context.Context, userID, totpCode, password string) error {
	uid, _ := uuid.Parse(userID)
	user, err := uc.userRepo.GetUserByID(ctx, uid)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}

	// Require password verification.
	valid, err := crypto.VerifyPassword(password, user.PasswordHash)
	if err != nil || !valid {
		return &authErr{Code: domain.ErrCodeInvalidCredentials, Msg: "invalid password"}
	}

	// Require TOTP verification.
	twoFA, err := uc.userRepo.Get2FA(ctx, uid)
	if err != nil || twoFA == nil || !twoFA.IsEnabled {
		return fmt.Errorf("2FA not enabled")
	}

	secret, err := crypto.DecryptAES256(twoFA.SecretEncrypted, uc.aesKey)
	if err != nil {
		return fmt.Errorf("decrypt secret: %w", err)
	}

	validCode, err := totp.ValidateTOTPCode(secret, totpCode)
	if err != nil || !validCode {
		return &authErr{Code: domain.ErrCodeInvalid2FA, Msg: "invalid TOTP code"}
	}

	twoFA.IsEnabled = false
	return uc.userRepo.Update2FA(ctx, twoFA)
}

// ───────────────────────────────────────────────────────────────────────────
// ChangePassword
// ───────────────────────────────────────────────────────────────────────────

func (uc *authUseCaseImpl) ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error {
	uid, _ := uuid.Parse(userID)
	user, err := uc.userRepo.GetUserByID(ctx, uid)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}

	// Verify old password.
	valid, err := crypto.VerifyPassword(oldPassword, user.PasswordHash)
	if err != nil || !valid {
		return &authErr{Code: domain.ErrCodeInvalidCredentials, Msg: "current password is incorrect"}
	}

	// Validate new password strength.
	if err := validatePasswordStrength(newPassword); err != nil {
		return &authErr{Code: domain.ErrCodeWeakPassword, Msg: err.Error()}
	}

	// Hash and store new password.
	newHash, err := crypto.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("hash new password: %w", err)
	}
	if err := uc.userRepo.UpdatePassword(ctx, uid, newHash); err != nil {
		return fmt.Errorf("update password: %w", err)
	}

	// Revoke all sessions — force re-login on all devices.
	_ = uc.sessionRepo.RevokeAllUserSessions(ctx, uid)

	_ = uc.publisher.PublishPasswordChanged(ctx, events.PasswordChanged{
		UserID:    userID,
		Timestamp: time.Now().UTC(),
	})
	return nil
}

// ───────────────────────────────────────────────────────────────────────────
// Internal helpers
// ───────────────────────────────────────────────────────────────────────────

func (uc *authUseCaseImpl) issueTokensAndCreateSession(ctx context.Context, userID uuid.UUID, device domain.DeviceInfo) (*domain.AuthTokens, error) {
	// Generate refresh token.
	refreshToken, err := authjwt.GenerateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}
	refreshHash := crypto.HashToken(refreshToken)

	// Create session.
	session := &domain.UserSession{
		ID:               uuid.New(),
		UserID:           userID,
		DeviceID:         device.DeviceID,
		DeviceName:       device.DeviceName,
		IPAddress:        device.IPAddress,
		UserAgent:        device.UserAgent,
		RefreshTokenHash: refreshHash,
		IsActive:         true,
		LastActiveAt:     time.Now().UTC(),
		ExpiresAt:        time.Now().UTC().Add(authjwt.RefreshTokenTTL),
	}
	if err := uc.sessionRepo.CreateSession(ctx, session); err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	// Generate access token.
	accessToken, err := uc.jwtMgr.GenerateAccessToken(userID.String(), session.ID.String())
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	return &domain.AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(authjwt.AccessTokenTTL.Seconds()),
		TokenType:    "Bearer",
	}, nil
}

func (uc *authUseCaseImpl) detectSuspiciousLogin(ctx context.Context, userID uuid.UUID, device domain.DeviceInfo) {
	sessions, err := uc.sessionRepo.GetActiveSessionsByUser(ctx, userID)
	if err != nil {
		return
	}

	isNewDevice := true
	for _, s := range sessions {
		if s.DeviceID == device.DeviceID {
			isNewDevice = false
			break
		}
	}

	if isNewDevice && len(sessions) > 1 {
		_ = uc.publisher.PublishSuspiciousLogin(ctx, events.SuspiciousLoginDetected{
			UserID:    userID.String(),
			IPAddress: device.IPAddress,
			DeviceID:  device.DeviceID,
			Reason:    "login from new device",
			Timestamp: time.Now().UTC(),
		})
	}
}

// ───────────────────────────────────────────────────────────────────────────
// Validation helpers
// ───────────────────────────────────────────────────────────────────────────

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func isValidEmail(email string) bool {
	return emailRegex.MatchString(email)
}

func validatePasswordStrength(pw string) error {
	if len(pw) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}
	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, c := range pw {
		switch {
		case unicode.IsUpper(c):
			hasUpper = true
		case unicode.IsLower(c):
			hasLower = true
		case unicode.IsDigit(c):
			hasDigit = true
		case unicode.IsPunct(c) || unicode.IsSymbol(c):
			hasSpecial = true
		}
	}
	if !hasUpper {
		return fmt.Errorf("password must contain at least one uppercase letter")
	}
	if !hasLower {
		return fmt.Errorf("password must contain at least one lowercase letter")
	}
	if !hasDigit {
		return fmt.Errorf("password must contain at least one digit")
	}
	if !hasSpecial {
		return fmt.Errorf("password must contain at least one special character")
	}
	return nil
}

func generateReferralCode() (string, error) {
	b, err := crypto.GenerateSecureRandom(6)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b)[:8], nil
}

// authErr carries a structured error code for consistent API responses.
type authErr struct {
	Code string
	Msg  string
}

func (e *authErr) Error() string { return e.Msg }

// IsAuthError checks if an error is a structured auth error.
func IsAuthError(err error) (*authErr, bool) {
	var ae *authErr
	if errors.As(err, &ae) {
		return ae, true
	}
	return nil, false
}
