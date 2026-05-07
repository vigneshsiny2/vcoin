package middleware

import (
	"net"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"vcoins/user-service/domain"
)

const (
	ContextKeyDeviceID   = "deviceID"
	ContextKeyDeviceName = "deviceName"
	ContextKeyIPAddress  = "ipAddress"
	ContextKeyUserAgent  = "userAgent"
)

// DeviceRequired extracts and validates device information from request headers.
// Required headers: X-Device-ID (UUID format).
// Optional: X-Device-Name.
func DeviceRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		deviceID := c.GetHeader("X-Device-ID")
		if deviceID == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error": domain.AuthError{
					Code:    domain.ErrCodeDeviceIDMissing,
					Message: "X-Device-ID header is required",
				},
			})
			return
		}

		// Validate UUID format.
		if _, err := uuid.Parse(deviceID); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error": domain.AuthError{
					Code:    domain.ErrCodeDeviceIDMissing,
					Message: "X-Device-ID must be a valid UUID",
				},
			})
			return
		}

		deviceName := c.GetHeader("X-Device-Name")
		if deviceName == "" {
			deviceName = "Unknown Device"
		}

		c.Set(ContextKeyDeviceID, deviceID)
		c.Set(ContextKeyDeviceName, deviceName)
		c.Set(ContextKeyIPAddress, RealIP(c))
		c.Set(ContextKeyUserAgent, c.Request.UserAgent())
		c.Next()
	}
}

// RealIP extracts the client's real IP address, handling X-Forwarded-For,
// X-Real-IP, and falling back to RemoteAddr.
func RealIP(c *gin.Context) string {
	// 1. X-Forwarded-For (first untrusted IP).
	if xff := c.GetHeader("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		ip := strings.TrimSpace(parts[0])
		if parsedIP := net.ParseIP(ip); parsedIP != nil {
			return ip
		}
	}

	// 2. X-Real-IP.
	if xri := c.GetHeader("X-Real-IP"); xri != "" {
		if parsedIP := net.ParseIP(xri); parsedIP != nil {
			return xri
		}
	}

	// 3. RemoteAddr (strip port).
	host, _, err := net.SplitHostPort(c.Request.RemoteAddr)
	if err != nil {
		return c.Request.RemoteAddr
	}
	return host
}

// GetDeviceInfo is a helper to extract device info from Gin context.
func GetDeviceInfo(c *gin.Context) domain.DeviceInfo {
	return domain.DeviceInfo{
		DeviceID:   getString(c, ContextKeyDeviceID),
		DeviceName: getString(c, ContextKeyDeviceName),
		IPAddress:  getString(c, ContextKeyIPAddress),
		UserAgent:  getString(c, ContextKeyUserAgent),
	}
}

func getString(c *gin.Context, key string) string {
	v, ok := c.Get(key)
	if !ok {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return s
}
