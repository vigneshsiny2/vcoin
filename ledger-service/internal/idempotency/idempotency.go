package idempotency

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	defaultTTL    = 24 * time.Hour
	keyPrefix     = "ledger:idempotency:"
)

// CachedResponse is stored in Redis after a successful ledger transaction.
type CachedResponse struct {
	StatusCode int             `json:"status_code"`
	Body       json.RawMessage `json:"body"`
}

// Store provides Redis-backed idempotency checks.
type Store struct {
	rdb *redis.Client
	ttl time.Duration
}

// NewStore creates a new idempotency store.
func NewStore(rdb *redis.Client) *Store {
	return &Store{rdb: rdb, ttl: defaultTTL}
}

// Check looks up the referenceID in Redis.
// Returns (cachedResponse, true) if the key exists (duplicate request).
// Returns (nil, false) if the key does not exist (first request).
func (s *Store) Check(ctx context.Context, referenceID string) (*CachedResponse, bool, error) {
	key := keyPrefix + referenceID
	val, err := s.rdb.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("redis get %s: %w", key, err)
	}

	var cached CachedResponse
	if err := json.Unmarshal(val, &cached); err != nil {
		return nil, false, fmt.Errorf("unmarshal cached response: %w", err)
	}
	return &cached, true, nil
}

// Store saves the response for a referenceID with a 24-hour TTL.
func (s *Store) Save(ctx context.Context, referenceID string, resp CachedResponse) error {
	key := keyPrefix + referenceID
	val, err := json.Marshal(resp)
	if err != nil {
		return fmt.Errorf("marshal response: %w", err)
	}
	return s.rdb.Set(ctx, key, val, s.ttl).Err()
}
