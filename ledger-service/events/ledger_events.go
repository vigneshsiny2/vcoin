package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
)

// ───────────────────────────────────────────────────────────────────────────
// Event structs published to Kafka after every successful ledger transaction
// ───────────────────────────────────────────────────────────────────────────

const (
	TopicLedgerTransactionCreated = "ledger.transaction_created"
	TopicBalanceUpdated           = "ledger.balance_updated"
)

// LedgerTransactionCreated is published after every successful CreateTransaction.
type LedgerTransactionCreated struct {
	TransactionID    string   `json:"transaction_id"`
	ReferenceID      string   `json:"reference_id"`
	TransactionType  string   `json:"transaction_type"`
	AffectedAccounts []string `json:"affected_accounts"`
	CreatedAt        time.Time `json:"created_at"`
}

// BalanceUpdated is published as a lightweight signal so downstream services
// (e.g. websocket-service) know to re-query the user's balance.
type BalanceUpdated struct {
	UserID        string `json:"user_id"`
	TransactionID string `json:"transaction_id"`
}

// ───────────────────────────────────────────────────────────────────────────
// Publisher interface + Kafka implementation
// ───────────────────────────────────────────────────────────────────────────

// LedgerEventPublisher abstracts event publishing so it can be mocked in tests.
type LedgerEventPublisher interface {
	PublishTransactionCreated(ctx context.Context, evt LedgerTransactionCreated) error
	PublishBalanceUpdated(ctx context.Context, evt BalanceUpdated) error
	Close() error
}

type kafkaPublisher struct {
	txWriter  *kafka.Writer
	balWriter *kafka.Writer
}

// NewKafkaPublisher creates a publisher backed by Kafka.
func NewKafkaPublisher(brokers []string) LedgerEventPublisher {
	return &kafkaPublisher{
		txWriter: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Topic:        TopicLedgerTransactionCreated,
			Balancer:     &kafka.LeastBytes{},
			BatchTimeout: 10 * time.Millisecond,
			Async:        true,
		},
		balWriter: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Topic:        TopicBalanceUpdated,
			Balancer:     &kafka.LeastBytes{},
			BatchTimeout: 10 * time.Millisecond,
			Async:        true,
		},
	}
}

func (p *kafkaPublisher) PublishTransactionCreated(ctx context.Context, evt LedgerTransactionCreated) error {
	val, err := json.Marshal(evt)
	if err != nil {
		return fmt.Errorf("marshal transaction event: %w", err)
	}
	return p.txWriter.WriteMessages(ctx, kafka.Message{
		Key:   []byte(evt.TransactionID),
		Value: val,
	})
}

func (p *kafkaPublisher) PublishBalanceUpdated(ctx context.Context, evt BalanceUpdated) error {
	val, err := json.Marshal(evt)
	if err != nil {
		return fmt.Errorf("marshal balance event: %w", err)
	}
	return p.balWriter.WriteMessages(ctx, kafka.Message{
		Key:   []byte(evt.UserID),
		Value: val,
	})
}

func (p *kafkaPublisher) Close() error {
	if err := p.txWriter.Close(); err != nil {
		return err
	}
	return p.balWriter.Close()
}

// ───────────────────────────────────────────────────────────────────────────
// No-op publisher for tests and local development
// ───────────────────────────────────────────────────────────────────────────

type noopPublisher struct{}

func NewNoopPublisher() LedgerEventPublisher            { return &noopPublisher{} }
func (n *noopPublisher) PublishTransactionCreated(context.Context, LedgerTransactionCreated) error { return nil }
func (n *noopPublisher) PublishBalanceUpdated(context.Context, BalanceUpdated) error               { return nil }
func (n *noopPublisher) Close() error                                                              { return nil }
