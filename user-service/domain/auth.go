package domain

import (
	"time"

	"github.com/google/uuid"
)

// ═══════════════════════════════════════════════════════════════════════════
// User Auth Domain
// ═══════════════════════════════════════════════════════════════════════════

type KYCStatus string

const (
	KYCStatusPending  KYCStatus = "pending"
	KYCStatusApproved KYCStatus = "approved"
	KYCStatusRejected KYCStatus = "rejected"
)

// User is the core user entity for authentication.
type User struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Email        string    `gorm:"type:varchar(320);uniqueIndex:idx_users_email;not null" json:"email"`
	Phone        *string   `gorm:"type:varchar(32)" json:"phone,omitempty"`
	PasswordHash string    `gorm:"type:varchar(255);not null" json:"-"`
	KYCStatus    KYCStatus `gorm:"type:varchar(16);not null;default:'pending'" json:"kyc_status"`
	IsActive     bool      `gorm:"not null;default:true" json:"is_active"`
	IsFrozen     bool      `gorm:"not null;default:false" json:"is_frozen"`
	ReferralCode string    `gorm:"type:varchar(16);uniqueIndex;not null" json:"referral_code"`
	ReferredBy   *uuid.UUID `gorm:"type:uuid" json:"referred_by,omitempty"`
	CreatedAt    time.Time `gorm:"not null;default:now()" json:"created_at"`
	UpdatedAt    time.Time `gorm:"not null;default:now()" json:"updated_at"`
}

func (User) TableName() string { return "users" }

// UserSession tracks active device sessions with hashed refresh tokens.
type UserSession struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID           uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	DeviceID         string    `gorm:"type:varchar(128);not null" json:"device_id"`
	DeviceName       string    `gorm:"type:varchar(255)" json:"device_name"`
	IPAddress        string    `gorm:"type:varchar(45);not null" json:"ip_address"`
	UserAgent        string    `gorm:"type:text;not null" json:"user_agent"`
	RefreshTokenHash string    `gorm:"type:varchar(255);not null" json:"-"`
	IsActive         bool      `gorm:"not null;default:true" json:"is_active"`
	LastActiveAt     time.Time `gorm:"not null;default:now()" json:"last_active_at"`
	ExpiresAt        time.Time `gorm:"not null" json:"expires_at"`
	CreatedAt        time.Time `gorm:"not null;default:now()" json:"created_at"`
}

func (UserSession) TableName() string { return "user_sessions" }

// TwoFAMethod defines supported 2FA methods.
type TwoFAMethod string

const (
	TwoFAMethodTOTP TwoFAMethod = "totp"
	TwoFAMethodSMS  TwoFAMethod = "sms"
)

// User2FA stores the encrypted TOTP secret and hashed backup codes.
type User2FA struct {
	ID              uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID          uuid.UUID   `gorm:"type:uuid;uniqueIndex;not null" json:"user_id"`
	Method          TwoFAMethod `gorm:"type:varchar(8);not null;default:'totp'" json:"method"`
	SecretEncrypted string      `gorm:"type:text;not null" json:"-"`
	IsEnabled       bool        `gorm:"not null;default:false" json:"is_enabled"`
	BackupCodesHash []string    `gorm:"type:text[];not null;default:'{}'" json:"-"`
	CreatedAt       time.Time   `gorm:"not null;default:now()" json:"created_at"`
	UpdatedAt       time.Time   `gorm:"not null;default:now()" json:"updated_at"`
}

func (User2FA) TableName() string { return "user_2fa" }

// AuthTokens is returned to the client on successful authentication.
type AuthTokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"` // seconds until access token expires
	TokenType    string `json:"token_type"` // always "Bearer"
}

// TokenType distinguishes access, refresh, and partial (pre-2FA) tokens.
type TokenType string

const (
	TokenTypeAccess      TokenType = "access"
	TokenTypeRefresh     TokenType = "refresh"
	TokenTypeAdminAccess TokenType = "admin_access"
	TokenTypePartial     TokenType = "partial" // pre-2FA completion
)

// TokenClaims contains the claims set embedded in a JWT.
type TokenClaims struct {
	UserID    string    `json:"uid"`
	SessionID string    `json:"sid"`
	TokenType TokenType `json:"typ"`
	TokenID   string    `json:"jti"` // unique ID for revocation
	IssuedAt  time.Time `json:"iat"`
	ExpiresAt time.Time `json:"exp"`
}

// ═══════════════════════════════════════════════════════════════════════════
// Admin Auth Domain
// ═══════════════════════════════════════════════════════════════════════════

type AdminRole string

const (
	AdminRoleSuperAdmin   AdminRole = "super_admin"
	AdminRoleRiskManager  AdminRole = "risk_manager"
	AdminRoleCompliance   AdminRole = "compliance"
	AdminRoleSupport      AdminRole = "support"
	AdminRoleReadOnly     AdminRole = "read_only"
)

func (r AdminRole) IsValid() bool {
	switch r {
	case AdminRoleSuperAdmin, AdminRoleRiskManager,
		AdminRoleCompliance, AdminRoleSupport, AdminRoleReadOnly:
		return true
	}
	return false
}

// AdminUser holds admin credentials and role.
type AdminUser struct {
	ID                  uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Email               string    `gorm:"type:varchar(320);uniqueIndex;not null" json:"email"`
	PasswordHash        string    `gorm:"type:varchar(255);not null" json:"-"`
	Role                AdminRole `gorm:"type:varchar(32);not null;default:'read_only'" json:"role"`
	IsActive            bool      `gorm:"not null;default:true" json:"is_active"`
	Is2FAEnabled        bool      `gorm:"not null;default:false" json:"is_2fa_enabled"`
	TOTPSecretEncrypted *string   `gorm:"type:text" json:"-"`
	LastLoginAt         *time.Time `gorm:"" json:"last_login_at,omitempty"`
	CreatedAt           time.Time `gorm:"not null;default:now()" json:"created_at"`
	UpdatedAt           time.Time `gorm:"not null;default:now()" json:"updated_at"`
}

func (AdminUser) TableName() string { return "admin_users" }

// AdminAuditLog is an immutable record of every admin action.
type AdminAuditLog struct {
	ID           uuid.UUID              `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	AdminID      uuid.UUID              `gorm:"type:uuid;not null;index" json:"admin_id"`
	ActionType   string                 `gorm:"type:varchar(64);not null" json:"action_type"`
	TargetType   string                 `gorm:"type:varchar(64);not null" json:"target_type"`
	TargetID     string                 `gorm:"type:varchar(128);not null" json:"target_id"`
	OldValue     map[string]interface{} `gorm:"type:jsonb;default:'{}'" json:"old_value"`
	NewValue     map[string]interface{} `gorm:"type:jsonb;default:'{}'" json:"new_value"`
	IPAddress    string                 `gorm:"type:varchar(45);not null" json:"ip_address"`
	PreviousHash *string                `gorm:"type:char(64)" json:"previous_hash"`
	CurrentHash  string                 `gorm:"type:char(64);not null" json:"current_hash"`
	CreatedAt    time.Time              `gorm:"not null;default:now()" json:"created_at"`
}

func (AdminAuditLog) TableName() string { return "admin_audit_logs" }

// AdminPermissions defines which actions each role can perform.
var AdminPermissions = map[AdminRole][]string{
	AdminRoleSuperAdmin: {
		"admin.create", "admin.delete", "admin.role_change",
		"user.freeze", "user.unfreeze", "user.kyc_override",
		"withdrawal.approve", "withdrawal.reject",
		"hedge_rule.create", "hedge_rule.update", "hedge_rule.delete",
		"risk_param.update", "fee.change",
		"balance.adjust", "audit.view", "exposure.view",
		"binance.view", "report.export",
	},
	AdminRoleRiskManager: {
		"user.freeze", "user.unfreeze",
		"hedge_rule.create", "hedge_rule.update", "hedge_rule.delete",
		"risk_param.update",
		"exposure.view", "binance.view", "audit.view",
	},
	AdminRoleCompliance: {
		"user.freeze", "user.unfreeze", "user.kyc_override",
		"withdrawal.approve", "withdrawal.reject",
		"audit.view", "report.export",
	},
	AdminRoleSupport: {
		"user.kyc_override",
		"audit.view",
	},
	AdminRoleReadOnly: {
		"audit.view", "exposure.view",
	},
}

// HasPermission checks if the given role has the specified permission.
func HasPermission(role AdminRole, action string) bool {
	perms, ok := AdminPermissions[role]
	if !ok {
		return false
	}
	for _, p := range perms {
		if p == action {
			return true
		}
	}
	return false
}

// ═══════════════════════════════════════════════════════════════════════════
// Auth DTOs (request / response structs used by handlers)
// ═══════════════════════════════════════════════════════════════════════════

type RegisterRequest struct {
	Email      string  `json:"email"       binding:"required,email"`
	Password   string  `json:"password"    binding:"required,min=8"`
	Phone      *string `json:"phone"`
	ReferralCode *string `json:"referral_code"`
}

type LoginRequest struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type Complete2FARequest struct {
	PartialToken string `json:"partial_token" binding:"required"`
	TOTPCode     string `json:"totp_code"`
	BackupCode   string `json:"backup_code"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type Setup2FAResponse struct {
	Secret      string   `json:"secret"`
	QRCodeURL   string   `json:"qr_code_url"`
	BackupCodes []string `json:"backup_codes"`
}

type Enable2FARequest struct {
	TOTPCode string `json:"totp_code" binding:"required"`
}

type Disable2FARequest struct {
	TOTPCode string `json:"totp_code" binding:"required"`
	Password string `json:"password"  binding:"required"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8"`
}

type DeviceInfo struct {
	DeviceID   string `json:"device_id"`
	DeviceName string `json:"device_name"`
	IPAddress  string `json:"ip_address"`
	UserAgent  string `json:"user_agent"`
}

// SessionInfo is returned when listing active sessions.
type SessionInfo struct {
	ID           string    `json:"id"`
	DeviceName   string    `json:"device_name"`
	IPAddress    string    `json:"ip_address"`
	LastActiveAt time.Time `json:"last_active_at"`
	CreatedAt    time.Time `json:"created_at"`
	IsCurrent    bool      `json:"is_current"`
}

// AuthError provides structured error responses.
type AuthError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Sentinel error codes.
const (
	ErrCodeInvalidCredentials = "INVALID_CREDENTIALS"
	ErrCodeUserFrozen         = "USER_FROZEN"
	ErrCodeUserInactive       = "USER_INACTIVE"
	ErrCodeEmailTaken         = "EMAIL_ALREADY_REGISTERED"
	ErrCodeWeakPassword       = "WEAK_PASSWORD"
	ErrCodeInvalid2FA         = "INVALID_2FA_CODE"
	ErrCode2FARequired        = "2FA_REQUIRED"
	ErrCodeTokenExpired       = "TOKEN_EXPIRED"
	ErrCodeTokenRevoked       = "TOKEN_REVOKED"
	ErrCodeTokenInvalid       = "TOKEN_INVALID"
	ErrCodeSessionExpired     = "SESSION_EXPIRED"
	ErrCodeRateLimited        = "RATE_LIMITED"
	ErrCodeDeviceIDMissing    = "DEVICE_ID_MISSING"
	ErrCodeForbidden          = "FORBIDDEN"
	ErrCodeInternalError      = "INTERNAL_ERROR"
)
