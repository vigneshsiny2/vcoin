package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"vcoins/user-service/domain"
)

// RateLimitConfig defines rate limiting parameters for a specific endpoint.
type RateLimitConfig struct {
	KeyPrefix string        // e.g. "rl:login"
	Window    time.Duration // sliding window size
	MaxHits   int           // max requests within the window
	ByIP      bool          // if true, key is by IP; if false, key by user ID
}

// Predefined rate limit configurations.
var (
	RateLimitRegister = RateLimitConfig{KeyPrefix: "rl:register", Window: time.Hour, MaxHits: 5, ByIP: true}
	RateLimitLogin    = RateLimitConfig{KeyPrefix: "rl:login", Window: 15 * time.Minute, MaxHits: 10, ByIP: true}
	RateLimit2FA      = RateLimitConfig{KeyPrefix: "rl:2fa", Window: 15 * time.Minute, MaxHits: 5, ByIP: false}
	RateLimitRefresh  = RateLimitConfig{KeyPrefix: "rl:refresh", Window: time.Hour, MaxHits: 30, ByIP: false}
	RateLimitGlobal   = RateLimitConfig{KeyPrefix: "rl:global", Window: time.Minute, MaxHits: 100, ByIP: true}
)

// RateLimiter returns a Gin middleware that enforces sliding-window rate limits.
func RateLimiter(rdb *redis.Client, cfg RateLimitConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		var key string
		if cfg.ByIP {
			key = fmt.Sprintf("%s:%s", cfg.KeyPrefix, RealIP(c))
		} else {
			uid, exists := c.Get(ContextKeyUserID)
			if exists {
				key = fmt.Sprintf("%s:%s", cfg.KeyPrefix, uid.(string))
			} else {
				key = fmt.Sprintf("%s:%s", cfg.KeyPrefix, RealIP(c))
			}
		}

		ctx := c.Request.Context()
		allowed, remaining, retryAfter, err := slidingWindowCheck(ctx, rdb, key, cfg.Window, cfg.MaxHits)
		if err != nil {
			// On Redis error, fail open (don't block legitimate traffic).
			c.Next()
			return
		}

		c.Header("X-RateLimit-Limit", strconv.Itoa(cfg.MaxHits))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))

		if !allowed {
			c.Header("Retry-After", strconv.FormatInt(retryAfter, 10))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": domain.AuthError{
					Code:    domain.ErrCodeRateLimited,
					Message: "too many requests, try again later",
				},
			})
			return
		}
		c.Next()
	}
}

// slidingWindowCheck implements a Redis sliding-window rate limiter.
// Returns (allowed, remaining, retryAfterSec, error).
func slidingWindowCheck(ctx context.Context, rdb *redis.Client, key string, window time.Duration, maxHits int) (bool, int, int64, error) {
	now := time.Now().UnixMilli()
	windowStart := now - window.Milliseconds()

	pipe := rdb.Pipeline()

	// Remove entries outside the current window.
	pipe.ZRemRangeByScore(ctx, key, "0", strconv.FormatInt(windowStart, 10))

	// Count current entries.
	countCmd := pipe.ZCard(ctx, key)

	// Add current request.
	pipe.ZAdd(ctx, key, redis.Z{Score: float64(now), Member: now})

	// Set expiry on the key.
	pipe.Expire(ctx, key, window)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return true, maxHits, 0, fmt.Errorf("redis pipeline: %w", err)
	}

	count := int(countCmd.Val())
	remaining := maxHits - count - 1
	if remaining < 0 {
		remaining = 0
	}

	if count >= maxHits {
		retryAfter := window.Seconds()
		return false, 0, int64(retryAfter), nil
	}

	return true, remaining, 0, nil
}
