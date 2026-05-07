package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/shopspring/decimal"
)

const (
	TopicOrderCreated     = "orders.created"
	TopicOrderFilled      = "orders.filled"
	TopicOrderCancelled   = "orders.cancelled"
	TopicPositionUpdated  = "positions.updated"
	TopicPositionClosed   = "positions.closed"
)

type OrderCreated struct {
	OrderID   string           `json:"order_id"`
	UserID    string           `json:"user_id"`
	Symbol    string           `json:"symbol"`
	Side      string           `json:"side"`
	OrderType string           `json:"order_type"`
	Quantity  decimal.Decimal  `json:"quantity"`
	Price     *decimal.Decimal `json:"price,omitempty"`
	Timestamp time.Time        `json:"timestamp"`
}

type OrderFilled struct {
	OrderID    string          `json:"order_id"`
	UserID     string          `json:"user_id"`
	Symbol     string          `json:"symbol"`
	Side       string          `json:"side"`
	Quantity   decimal.Decimal `json:"quantity"`
	FillPrice  decimal.Decimal `json:"fill_price"`
	Fee        decimal.Decimal `json:"fee"`
	MarketType string          `json:"market_type"`
	Timestamp  time.Time       `json:"timestamp"`
}

type OrderCancelled struct {
	OrderID   string    `json:"order_id"`
	UserID    string    `json:"user_id"`
	Symbol    string    `json:"symbol"`
	Timestamp time.Time `json:"timestamp"`
}

type PositionUpdated struct {
	UserID           string          `json:"user_id"`
	Symbol           string          `json:"symbol"`
	Side             string          `json:"side"`
	Quantity         decimal.Decimal `json:"quantity"`
	EntryPrice       decimal.Decimal `json:"entry_price"`
	Margin           decimal.Decimal `json:"margin"`
	LiquidationPrice decimal.Decimal `json:"liquidation_price"`
	Timestamp        time.Time       `json:"timestamp"`
}

type PositionClosed struct {
	UserID      string          `json:"user_id"`
	Symbol      string          `json:"symbol"`
	RealizedPnL decimal.Decimal `json:"realized_pnl"`
	Timestamp   time.Time       `json:"timestamp"`
}

// OrderEventPublisher abstracts event publishing.
type OrderEventPublisher interface {
	PublishOrderCreated(ctx context.Context, evt OrderCreated) error
	PublishOrderFilled(ctx context.Context, evt OrderFilled) error
	PublishOrderCancelled(ctx context.Context, evt OrderCancelled) error
	PublishPositionUpdated(ctx context.Context, evt PositionUpdated) error
	PublishPositionClosed(ctx context.Context, evt PositionClosed) error
	Close() error
}

type kafkaOrderPublisher struct{ writer *kafka.Writer }

func NewKafkaOrderPublisher(brokers []string) OrderEventPublisher {
	return &kafkaOrderPublisher{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Balancer:     &kafka.LeastBytes{},
			BatchTimeout: 10 * time.Millisecond,
			Async:        true,
		},
	}
}

func (p *kafkaOrderPublisher) publish(ctx context.Context, topic, key string, evt interface{}) error {
	val, err := json.Marshal(evt)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}
	return p.writer.WriteMessages(ctx, kafka.Message{Topic: topic, Key: []byte(key), Value: val})
}

func (p *kafkaOrderPublisher) PublishOrderCreated(ctx context.Context, evt OrderCreated) error {
	return p.publish(ctx, TopicOrderCreated, evt.OrderID, evt)
}
func (p *kafkaOrderPublisher) PublishOrderFilled(ctx context.Context, evt OrderFilled) error {
	return p.publish(ctx, TopicOrderFilled, evt.OrderID, evt)
}
func (p *kafkaOrderPublisher) PublishOrderCancelled(ctx context.Context, evt OrderCancelled) error {
	return p.publish(ctx, TopicOrderCancelled, evt.OrderID, evt)
}
func (p *kafkaOrderPublisher) PublishPositionUpdated(ctx context.Context, evt PositionUpdated) error {
	return p.publish(ctx, TopicPositionUpdated, evt.UserID, evt)
}
func (p *kafkaOrderPublisher) PublishPositionClosed(ctx context.Context, evt PositionClosed) error {
	return p.publish(ctx, TopicPositionClosed, evt.UserID, evt)
}
func (p *kafkaOrderPublisher) Close() error { return p.writer.Close() }

// NoopOrderPublisher for testing.
type NoopOrderPublisher struct{}

func NewNoopOrderPublisher() OrderEventPublisher                                  { return &NoopOrderPublisher{} }
func (n *NoopOrderPublisher) PublishOrderCreated(context.Context, OrderCreated) error   { return nil }
func (n *NoopOrderPublisher) PublishOrderFilled(context.Context, OrderFilled) error     { return nil }
func (n *NoopOrderPublisher) PublishOrderCancelled(context.Context, OrderCancelled) error { return nil }
func (n *NoopOrderPublisher) PublishPositionUpdated(context.Context, PositionUpdated) error { return nil }
func (n *NoopOrderPublisher) PublishPositionClosed(context.Context, PositionClosed) error { return nil }
func (n *NoopOrderPublisher) Close() error                                                { return nil }
