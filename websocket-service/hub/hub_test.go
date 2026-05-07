package hub_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"vcoins/websocket-service/domain"
	"vcoins/websocket-service/hub"
)

// ═══════════════════════════════════════════════════════════════════════════
// Helpers
// ═══════════════════════════════════════════════════════════════════════════

// mockClient creates a client without a real WebSocket connection.
func mockClient(id string) *domain.Client {
	return &domain.Client{
		ID:            id,
		Send:          make(chan []byte, domain.SendBufferSize),
		Subscriptions: make(map[string]bool),
		ConnectedAt:   time.Now().UTC(),
		LastPingAt:    time.Now().UTC(),
	}
}

func authedClient(id, userID string) *domain.Client {
	c := mockClient(id)
	c.SetAuthenticated(userID)
	return c
}

// runHub starts the hub in a background goroutine and returns a cancel func.
func setupHub() (*hub.ConnectionManager, func()) {
	cm := hub.NewConnectionManager(100_000)
	ctx, cancel := contextWithTimeout(5 * time.Second)
	go cm.Run(ctx)
	return cm, cancel
}

func contextWithTimeout(d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), d)
}

// ═══════════════════════════════════════════════════════════════════════════
// 1. Subscribe to public channel (success)
// ═══════════════════════════════════════════════════════════════════════════

func TestSubscribePublicChannel(t *testing.T) {
	cm := hub.NewConnectionManager(100_000)
	client := mockClient("c1")
	// Manually add to clients map for test.
	cm.TestRegister(client)

	err := cm.Subscribe("c1", "ticker:BTCUSDT")
	if err != nil {
		t.Fatalf("subscribe public channel failed: %v", err)
	}

	count := cm.GetChannelSubscriberCount("ticker:BTCUSDT")
	if count != 1 {
		t.Errorf("expected 1 subscriber, got %d", count)
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// 2. Subscribe to private channel without auth (fail)
// ═══════════════════════════════════════════════════════════════════════════

func TestSubscribePrivateChannelNoAuth(t *testing.T) {
	cm := hub.NewConnectionManager(100_000)
	client := mockClient("c1") // NOT authenticated
	cm.TestRegister(client)

	err := cm.Subscribe("c1", "user:orders:abc123")
	if err == nil {
		t.Fatal("expected error subscribing to private channel without auth")
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// 3. Subscribe to another user's private channel (fail)
// ═══════════════════════════════════════════════════════════════════════════

func TestSubscribeOtherUserPrivateChannel(t *testing.T) {
	cm := hub.NewConnectionManager(100_000)
	client := authedClient("c1", "user_AAA")
	cm.TestRegister(client)

	err := cm.Subscribe("c1", "user:orders:user_BBB")
	if err == nil {
		t.Fatal("expected error subscribing to another user's channel")
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// 4. Authenticated user subscribes to own private channel (success)
// ═══════════════════════════════════════════════════════════════════════════

func TestSubscribeOwnPrivateChannel(t *testing.T) {
	cm := hub.NewConnectionManager(100_000)
	client := authedClient("c1", "user_AAA")
	cm.TestRegister(client)

	err := cm.Subscribe("c1", "user:orders:user_AAA")
	if err != nil {
		t.Fatalf("subscribe to own channel failed: %v", err)
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// 5. Slow client detection — buffer full → drop message
// ═══════════════════════════════════════════════════════════════════════════

func TestSlowClientDrop(t *testing.T) {
	cm := hub.NewConnectionManager(100_000)
	client := mockClient("c1")
	cm.TestRegister(client)
	_ = cm.Subscribe("c1", "ticker:BTCUSDT")

	// Fill client buffer to capacity.
	for i := 0; i < domain.SendBufferSize; i++ {
		client.Send <- []byte("fill")
	}

	// Next broadcast should not block — message is dropped.
	done := make(chan bool, 1)
	go func() {
		cm.BroadcastToChannel("ticker:BTCUSDT", []byte("should-be-dropped"))
		done <- true
	}()

	select {
	case <-done:
		// Broadcast completed without blocking — correct behavior.
	case <-time.After(1 * time.Second):
		t.Fatal("broadcast blocked on slow client — MUST NOT HAPPEN")
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// 6. Broadcast to many clients (benchmark)
// ═══════════════════════════════════════════════════════════════════════════

func BenchmarkBroadcast1000Clients(b *testing.B) {
	cm := hub.NewConnectionManager(100_000)
	for i := 0; i < 1000; i++ {
		client := mockClient(fmt.Sprintf("c%d", i))
		cm.TestRegister(client)
		_ = cm.Subscribe(client.ID, "ticker:BTCUSDT")
	}

	msg := []byte(`{"type":"ticker","channel":"ticker:BTCUSDT","data":{"lastPrice":"65000"},"timestamp":123}`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cm.BroadcastToChannel("ticker:BTCUSDT", msg)
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// 7. Connection limit enforcement
// ═══════════════════════════════════════════════════════════════════════════

func TestConnectionLimit(t *testing.T) {
	cm := hub.NewConnectionManager(5) // max 5 connections
	for i := 0; i < 5; i++ {
		cm.TestRegister(mockClient(fmt.Sprintf("c%d", i)))
	}
	if !cm.IsAtCapacity() {
		t.Error("should be at capacity with 5 connections")
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// 8. Channel extraction from private channel names
// ═══════════════════════════════════════════════════════════════════════════

func TestExtractUserID(t *testing.T) {
	cases := []struct{ channel, expected string }{
		{"user:orders:abc123", "abc123"},
		{"user:positions:xyz789", "xyz789"},
		{"user:balance:user_AAA", "user_AAA"},
		{"ticker:BTCUSDT", ""},
	}
	for _, tc := range cases {
		got := domain.ExtractUserIDFromChannel(tc.channel)
		if got != tc.expected {
			t.Errorf("ExtractUserID(%q) = %q, want %q", tc.channel, got, tc.expected)
		}
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// 9. IsPrivateChannel
// ═══════════════════════════════════════════════════════════════════════════

func TestIsPrivateChannel(t *testing.T) {
	if !domain.IsPrivateChannel("user:orders:abc123") {
		t.Error("user:orders should be private")
	}
	if domain.IsPrivateChannel("ticker:BTCUSDT") {
		t.Error("ticker should be public")
	}
	if domain.IsPrivateChannel("orderbook:ETHUSDT") {
		t.Error("orderbook should be public")
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// 10. Concurrent subscribe/unsubscribe safety
// ═══════════════════════════════════════════════════════════════════════════

func TestConcurrentSubscriptions(t *testing.T) {
	cm := hub.NewConnectionManager(100_000)
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		id := fmt.Sprintf("c%d", i)
		cm.TestRegister(mockClient(id))
	}

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			id := fmt.Sprintf("c%d", idx)
			_ = cm.Subscribe(id, "ticker:BTCUSDT")
			cm.Unsubscribe(id, "ticker:BTCUSDT")
			_ = cm.Subscribe(id, "ticker:ETHUSDT")
		}(i)
	}

	wg.Wait()
}

// Suppress import errors.
var _ = context.Background
