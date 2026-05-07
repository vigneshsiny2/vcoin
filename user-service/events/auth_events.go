package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
)

// Kafka topics for auth events.
const (
	TopicUserRegistered       = "auth.user_registered"
	TopicUserLoggedIn         = "auth.user_logged_in"
	TopicSuspiciousLogin      = "auth.suspicious_login"
	TopicPasswordChanged      = "auth.password_changed"
	TopicUser2FAEnabled       = "auth.user_2fa_enabled"
	TopicUserFrozen           = "auth.user_frozen"
)

// Event structs.

type UserRegistered struct {
	UserID     string    `json:"user_id"`
	Email      string    `json:"email"`
	ReferredBy string    `json:"referred_by,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

type UserLoggedIn struct {
	UserID    string    `json:"user_id"`
	DeviceID  string    `json:"device_id"`
	IPAddress string    `json:"ip_address"`
	Timestamp time.Time `json:"timestamp"`
}

type SuspiciousLoginDetected struct {
	UserID    string    `json:"user_id"`
	IPAddress string    `json:"ip_address"`
	DeviceID  string    `json:"device_id"`
	Reason    string    `json:"reason"`
	Timestamp time.Time `json:"timestamp"`
}

type PasswordChanged struct {
	UserID    string    `json:"user_id"`
	Timestamp time.Time `json:"timestamp"`
}

type User2FAEnabled struct {
	UserID    string    `json:"user_id"`
	Timestamp time.Time `json:"timestamp"`
}

type UserFrozen struct {
	UserID    string    `json:"user_id"`
	FrozenBy  string    `json:"frozen_by"`
	Reason    string    `json:"reason"`
	Timestamp time.Time `json:"timestamp"`
}

// AuthEventPublisher abstracts event publishing for testability.
type AuthEventPublisher interface {
	PublishUserRegistered(ctx context.Context, evt UserRegistered) error
	PublishUserLoggedIn(ctx context.Context, evt UserLoggedIn) error
	PublishSuspiciousLogin(ctx context.Context, evt SuspiciousLoginDetected) error
	PublishPasswordChanged(ctx context.Context, evt PasswordChanged) error
	PublishUser2FAEnabled(ctx context.Context, evt User2FAEnabled) error
	PublishUserFrozen(ctx context.Context, evt UserFrozen) error
	Close() error
}

// kafkaAuthPublisher implements AuthEventPublisher backed by Kafka.
type kafkaAuthPublisher struct {
	writer *kafka.Writer
}

func NewKafkaAuthPublisher(brokers []string) AuthEventPublisher {
	return &kafkaAuthPublisher{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Balancer:     &kafka.LeastBytes{},
			BatchTimeout: 10 * time.Millisecond,
			Async:        true,
		},
	}
}

func (p *kafkaAuthPublisher) publish(ctx context.Context, topic, key string, evt interface{}) error {
	val, err := json.Marshal(evt)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}
	return p.writer.WriteMessages(ctx, kafka.Message{
		Topic: topic,
		Key:   []byte(key),
		Value: val,
	})
}

func (p *kafkaAuthPublisher) PublishUserRegistered(ctx context.Context, evt UserRegistered) error {
	return p.publish(ctx, TopicUserRegistered, evt.UserID, evt)
}
func (p *kafkaAuthPublisher) PublishUserLoggedIn(ctx context.Context, evt UserLoggedIn) error {
	return p.publish(ctx, TopicUserLoggedIn, evt.UserID, evt)
}
func (p *kafkaAuthPublisher) PublishSuspiciousLogin(ctx context.Context, evt SuspiciousLoginDetected) error {
	return p.publish(ctx, TopicSuspiciousLogin, evt.UserID, evt)
}
func (p *kafkaAuthPublisher) PublishPasswordChanged(ctx context.Context, evt PasswordChanged) error {
	return p.publish(ctx, TopicPasswordChanged, evt.UserID, evt)
}
func (p *kafkaAuthPublisher) PublishUser2FAEnabled(ctx context.Context, evt User2FAEnabled) error {
	return p.publish(ctx, TopicUser2FAEnabled, evt.UserID, evt)
}
func (p *kafkaAuthPublisher) PublishUserFrozen(ctx context.Context, evt UserFrozen) error {
	return p.publish(ctx, TopicUserFrozen, evt.UserID, evt)
}
func (p *kafkaAuthPublisher) Close() error { return p.writer.Close() }

// NoopAuthPublisher is used in tests and local dev.
type NoopAuthPublisher struct{}

func NewNoopAuthPublisher() AuthEventPublisher                                       { return &NoopAuthPublisher{} }
func (n *NoopAuthPublisher) PublishUserRegistered(context.Context, UserRegistered) error { return nil }
func (n *NoopAuthPublisher) PublishUserLoggedIn(context.Context, UserLoggedIn) error     { return nil }
func (n *NoopAuthPublisher) PublishSuspiciousLogin(context.Context, SuspiciousLoginDetected) error {
	return nil
}
func (n *NoopAuthPublisher) PublishPasswordChanged(context.Context, PasswordChanged) error { return nil }
func (n *NoopAuthPublisher) PublishUser2FAEnabled(context.Context, User2FAEnabled) error   { return nil }
func (n *NoopAuthPublisher) PublishUserFrozen(context.Context, UserFrozen) error           { return nil }
func (n *NoopAuthPublisher) Close() error                                                   { return nil }
