package cache

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"vcoins/risk-engine/domain"
)

// PositionCache is a thread-safe in-memory cache of all open positions.
// Designed for sub-millisecond reads during real-time price updates.
type PositionCache struct {
	mu        sync.RWMutex
	positions map[string]*domain.Position   // key: "userID:symbol"
	bySymbol  map[string]map[string]bool    // symbol → set of keys
	prices    map[string]decimal.Decimal     // symbol → latest price
}

func NewPositionCache() *PositionCache {
	return &PositionCache{
		positions: make(map[string]*domain.Position),
		bySymbol:  make(map[string]map[string]bool),
		prices:    make(map[string]decimal.Decimal),
	}
}

func posKey(userID uuid.UUID, symbol string) string {
	return userID.String() + ":" + symbol
}

// UpdatePosition inserts or updates a position in the cache.
func (c *PositionCache) UpdatePosition(pos domain.Position) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := posKey(pos.UserID, pos.Symbol)
	c.positions[key] = &pos

	if c.bySymbol[pos.Symbol] == nil {
		c.bySymbol[pos.Symbol] = make(map[string]bool)
	}
	c.bySymbol[pos.Symbol][key] = true
}

// RemovePosition removes a position from the cache.
func (c *PositionCache) RemovePosition(userID uuid.UUID, symbol string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := posKey(userID, symbol)
	delete(c.positions, key)
	if s, ok := c.bySymbol[symbol]; ok {
		delete(s, key)
	}
}

// GetPosition retrieves a single position.
func (c *PositionCache) GetPosition(userID uuid.UUID, symbol string) *domain.Position {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.positions[posKey(userID, symbol)]
}

// GetAllPositionsForSymbol returns all open positions for a symbol.
func (c *PositionCache) GetAllPositionsForSymbol(symbol string) []domain.Position {
	c.mu.RLock()
	defer c.mu.RUnlock()

	keys, ok := c.bySymbol[symbol]
	if !ok {
		return nil
	}

	result := make([]domain.Position, 0, len(keys))
	for key := range keys {
		if pos, exists := c.positions[key]; exists {
			result = append(result, *pos)
		}
	}
	return result
}

// GetAllPositions returns all cached positions.
func (c *PositionCache) GetAllPositions() []domain.Position {
	c.mu.RLock()
	defer c.mu.RUnlock()

	result := make([]domain.Position, 0, len(c.positions))
	for _, pos := range c.positions {
		result = append(result, *pos)
	}
	return result
}

// UpdatePrice updates the latest price for a symbol.
func (c *PositionCache) UpdatePrice(symbol string, price decimal.Decimal) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.prices[symbol] = price
}

// GetPrice returns the latest cached price for a symbol.
func (c *PositionCache) GetPrice(symbol string) (decimal.Decimal, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	p, ok := c.prices[symbol]
	return p, ok
}

// GetPrices returns all cached prices.
func (c *PositionCache) GetPrices() map[string]decimal.Decimal {
	c.mu.RLock()
	defer c.mu.RUnlock()
	cp := make(map[string]decimal.Decimal, len(c.prices))
	for k, v := range c.prices {
		cp[k] = v
	}
	return cp
}

// Size returns the number of cached positions.
func (c *PositionCache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.positions)
}

// GetPositionByStr does a string-based lookup (parses UUID).
func (c *PositionCache) GetPositionByStr(userID, symbol string) *domain.Position {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil
	}
	return c.GetPosition(uid, symbol)
}

// PositionLoader loads positions from the database into the cache.
type PositionLoader interface {
	GetAllOpenPositions(ctx context.Context) ([]domain.Position, error)
}

// LoadFromDB populates the cache from the database on startup.
func (c *PositionCache) LoadFromDB(ctx context.Context, loader PositionLoader) error {
	positions, err := loader.GetAllOpenPositions(ctx)
	if err != nil {
		return err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	for i := range positions {
		pos := positions[i]
		key := posKey(pos.UserID, pos.Symbol)
		c.positions[key] = &pos
		if c.bySymbol[pos.Symbol] == nil {
			c.bySymbol[pos.Symbol] = make(map[string]bool)
		}
		c.bySymbol[pos.Symbol][key] = true
	}

	return nil
}
