package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"

	"vcoins/order-service/domain"
	"vcoins/order-service/internal/statemachine"
	"vcoins/order-service/repository"
)

const (
	limitOrderMaxAge = 30 * 24 * time.Hour // 30 days
	maxFillsPerTick  = 100
)

// PendingOrderProcessor watches price updates and fills queued limit/stop orders.
type PendingOrderProcessor struct {
	orderRepo  repository.OrderRepository
	executor   *OrderExecutor
	rdb        *redis.Client
}

func NewPendingOrderProcessor(
	orderRepo repository.OrderRepository,
	executor *OrderExecutor,
	rdb *redis.Client,
) *PendingOrderProcessor {
	return &PendingOrderProcessor{
		orderRepo: orderRepo,
		executor:  executor,
		rdb:       rdb,
	}
}

// Start subscribes to the price update channel and processes pending orders.
func (p *PendingOrderProcessor) Start(ctx context.Context) {
	pubsub := p.rdb.PSubscribe(ctx, "prices:ticker:*")
	defer pubsub.Close()

	ch := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-ch:
			if msg == nil {
				continue
			}
			// msg.Channel = "prices:ticker:BTCUSDT"
			symbol := msg.Channel[len("prices:ticker:"):]
			var tick domain.PriceTick
			tick.Symbol = symbol
			// Parse price from message payload (JSON).
			tick.MidPrice = parsePriceFromPayload(msg.Payload)
			tick.BidPrice = tick.MidPrice
			tick.AskPrice = tick.MidPrice
			tick.Timestamp = time.Now().UTC()

			p.checkPendingOrders(ctx, symbol, tick)
		}
	}
}

func (p *PendingOrderProcessor) checkPendingOrders(ctx context.Context, symbol string, tick domain.PriceTick) {
	// Check BUY limit orders: fill if currentPrice <= limitPrice.
	p.checkSide(ctx, symbol, domain.SideBuy, tick)
	// Check SELL limit orders: fill if currentPrice >= limitPrice.
	p.checkSide(ctx, symbol, domain.SideSell, tick)
}

func (p *PendingOrderProcessor) checkSide(ctx context.Context, symbol string, side domain.Side, tick domain.PriceTick) {
	key := fmt.Sprintf("pending:%s:%s", side, symbol)

	var orderIDs []string
	var err error

	if side == domain.SideBuy {
		// BUY: get orders with price >= current ask (highest first).
		orderIDs, err = p.rdb.ZRevRangeByScore(ctx, key, &redis.ZRangeBy{
			Min:   fmt.Sprintf("%f", tick.AskPrice.InexactFloat64()),
			Max:   "+inf",
			Count: maxFillsPerTick,
		}).Result()
	} else {
		// SELL: get orders with price <= current bid (lowest first).
		orderIDs, err = p.rdb.ZRangeByScore(ctx, key, &redis.ZRangeBy{
			Min:   "0",
			Max:   fmt.Sprintf("%f", tick.BidPrice.InexactFloat64()),
			Count: maxFillsPerTick,
		}).Result()
	}

	if err != nil || len(orderIDs) == 0 {
		return
	}

	for _, idStr := range orderIDs {
		oid, err := uuid.Parse(idStr)
		if err != nil {
			continue
		}

		order, err := p.orderRepo.GetOrderByID(ctx, oid)
		if err != nil || order == nil {
			p.rdb.ZRem(ctx, key, idStr)
			continue
		}

		// Skip if not in a fillable state.
		if order.Status != domain.OrderStatusAccepted && order.Status != domain.OrderStatusPartiallyFilled {
			p.rdb.ZRem(ctx, key, idStr)
			continue
		}

		// Fill the order through the executor.
		fillPrice := tick.AskPrice
		if side == domain.SideSell {
			fillPrice = tick.BidPrice
		}
		order.FillPrice = fillPrice

		_, err = p.executor.ExecuteOrder(ctx, order)
		if err != nil {
			log.Printf("pending fill failed order=%s: %v", idStr, err)
			continue
		}

		// Remove from pending set.
		p.rdb.ZRem(ctx, key, idStr)
	}
}

// ExpireOldOrders runs periodically to expire stale limit orders.
func (p *PendingOrderProcessor) ExpireOldOrders(ctx context.Context) {
	cutoff := time.Now().UTC().Add(-limitOrderMaxAge)
	orders, err := p.orderRepo.GetPendingOrdersBefore(ctx, cutoff)
	if err != nil {
		log.Printf("expire old orders: %v", err)
		return
	}

	for _, order := range orders {
		if statemachine.CanTransition(order.Status, domain.OrderStatusExpired) {
			_ = statemachine.Transition(&order, domain.OrderStatusExpired, "order expired (30 day limit)")
			_ = p.orderRepo.UpdateOrder(ctx, &order)

			pendingKey := fmt.Sprintf("pending:%s:%s", order.Side, order.Symbol)
			p.rdb.ZRem(ctx, pendingKey, order.ID.String())
		}
	}
}

func parsePriceFromPayload(payload string) decimal.Decimal {
	p, err := decimal.NewFromString(payload)
	if err != nil {
		return decimal.Zero
	}
	return p
}
