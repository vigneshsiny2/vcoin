package totp

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"

	"vcoins/user-service/internal/crypto"
)

const (
	issuerName       = "VCoins"
	backupCodeLen    = 8
	defaultCodeCount = 10
)

// TOTPSetup is returned when a user sets up 2FA.
type TOTPSetup struct {
	Secret      string   // raw base32 secret (to be encrypted before storage)
	QRCodeURL   string   // otpauth:// URI for QR code generation
	BackupCodes []string // plaintext backup codes (shown once, then hashed)
}

// GenerateTOTPSecret creates a new TOTP secret for the given user email.
// Returns the raw secret, QR code URL, and 10 backup codes.
func GenerateTOTPSecret(userEmail string) (*TOTPSetup, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      issuerName,
		AccountName: userEmail,
		Period:      30,
		Digits:      otp.DigitsSix,
		Algorithm:   otp.AlgorithmSHA1, // Google Authenticator compatibility
	})
	if err != nil {
		return nil, fmt.Errorf("generate TOTP key: %w", err)
	}

	backupCodes, err := GenerateBackupCodes(defaultCodeCount)
	if err != nil {
		return nil, fmt.Errorf("generate backup codes: %w", err)
	}

	return &TOTPSetup{
		Secret:      key.Secret(),
		QRCodeURL:   key.URL(),
		BackupCodes: backupCodes,
	}, nil
}

// ValidateTOTPCode validates a 6-digit TOTP code against the secret.
// Allows ±1 time step (30 sec) for clock drift.
func ValidateTOTPCode(secret, code string) (bool, error) {
	valid, err := totp.ValidateCustom(code, secret, time.Now().UTC(), totp.ValidateOpts{
		Period:    30,
		Skew:     1, // ±1 interval = 90 second window
		Digits:   otp.DigitsSix,
		Algorithm: otp.AlgorithmSHA1,
	})
	if err != nil {
		return false, fmt.Errorf("validate TOTP: %w", err)
	}
	return valid, nil
}

// GenerateBackupCodes creates n random alphanumeric codes of length backupCodeLen.
func GenerateBackupCodes(n int) ([]string, error) {
	const charset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // no 0/O/I/1 ambiguity
	codes := make([]string, n)
	for i := 0; i < n; i++ {
		code := make([]byte, backupCodeLen)
		for j := 0; j < backupCodeLen; j++ {
			idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
			if err != nil {
				return nil, fmt.Errorf("random int: %w", err)
			}
			code[j] = charset[idx.Int64()]
		}
		codes[i] = string(code)
	}
	return codes, nil
}

// HashBackupCodes hashes each backup code using SHA-256.
func HashBackupCodes(codes []string) []string {
	hashed := make([]string, len(codes))
	for i, c := range codes {
		hashed[i] = crypto.HashToken(strings.ToUpper(c))
	}
	return hashed
}

// ValidateBackupCode checks code against the hashed list.
// If valid, returns (true, updatedList) with the used code removed.
func ValidateBackupCode(code string, hashedCodes []string) (bool, []string, error) {
	needle := crypto.HashToken(strings.ToUpper(code))
	for i, h := range hashedCodes {
		if h == needle {
			// Remove used code from list.
			updated := make([]string, 0, len(hashedCodes)-1)
			updated = append(updated, hashedCodes[:i]...)
			updated = append(updated, hashedCodes[i+1:]...)
			return true, updated, nil
		}
	}
	return false, hashedCodes, nil
}
