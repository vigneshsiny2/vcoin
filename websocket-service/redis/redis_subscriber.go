package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	redisclient "github.com/redis/go-redis/v9"

	"vcoins/websocket-service/domain"
	"vcoins/websocket-service/hub"
)

// RedisSubscriber bridges Redis pub/sub channels to the WebSocket hub.
type RedisSubscriber struct {
	rdb          *redisclient.Client
	hub          *hub.ConnectionManager
	reconnectMax time.Duration
}

func NewRedisSubscriber(rdb *redisclient.Client, h *hub.ConnectionManager) *RedisSubscriber {
	return &RedisSubscriber{rdb: rdb, hub: h, reconnectMax: 30 * time.Second}
}

// Start subscribes to all price and user channels via PSUBSCRIBE.
func (rs *RedisSubscriber) Start(ctx context.Context) {
	patterns := []string{
		"prices:ticker:*",
		"prices:orderbook:*",
		"prices:trades:*",
		"user:orders:*",
		"user:positions:*",
		"user:balance:*",
		"user:notifications:*",
	}

	backoff := time.Second
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		pubsub := rs.rdb.PSubscribe(ctx, patterns...)
		log.Printf("redis subscriber connected, patterns=%v", patterns)
		backoff = time.Second // reset on successful connect

		rs.readLoop(ctx, pubsub)
		pubsub.Close()

		// Reconnect with exponential backoff.
		log.Printf("redis subscriber disconnected, reconnecting in %s", backoff)
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff *= 2
		if backoff > rs.reconnectMax {
			backoff = rs.reconnectMax
		}
	}
}

func (rs *RedisSubscriber) readLoop(ctx context.Context, pubsub *redisclient.PubSub) {
	ch := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			rs.handleMessage(msg)
		}
	}
}

func (rs *RedisSubscriber) handleMessage(msg *redisclient.Message) {
	wsChannel := mapRedisToWSChannel(msg.Channel)
	if wsChannel == "" {
		return
	}

	// Wrap in standard message envelope.
	envelope := domain.Message{
		Type:      channelTypeFromWS(wsChannel),
		Channel:   wsChannel,
		Data:      json.RawMessage(msg.Payload),
		Timestamp: time.Now().UnixMilli(),
	}

	data, err := json.Marshal(envelope)
	if err != nil {
		log.Printf("marshal error channel=%s: %v", wsChannel, err)
		return
	}

	rs.hub.BroadcastToChannel(wsChannel, data)

	// For ticker channels, also broadcast to ticker:all.
	if len(wsChannel) > 7 && wsChannel[:7] == "ticker:" && wsChannel != domain.ChannelTickerAll {
		rs.hub.BroadcastToChannel(domain.ChannelTickerAll, data)
	}
}

// mapRedisToWSChannel maps Redis pub/sub channel names to WebSocket channel names.
//
//	prices:ticker:BTCUSDT  → ticker:BTCUSDT
//	prices:orderbook:BTCUSDT → orderbook:BTCUSDT
//	prices:trades:BTCUSDT  → trades:BTCUSDT
//	user:orders:abc123     → user:orders:abc123  (pass-through)
func mapRedisToWSChannel(redisChannel string) string {
	// Price channels have "prices:" prefix.
	if len(redisChannel) > 8 && redisChannel[:8] == "prices:t" {
		// prices:ticker:X → ticker:X
		return redisChannel[len("prices:"):]
	}
	if len(redisChannel) > 8 && redisChannel[:8] == "prices:o" {
		// prices:orderbook:X → orderbook:X
		return redisChannel[len("prices:"):]
	}
	if len(redisChannel) > 8 && redisChannel[:8] == "prices:t" {
		// prices:trades:X → trades:X
		return redisChannel[len("prices:"):]
	}
	// User channels pass through directly.
	if len(redisChannel) > 5 && redisChannel[:5] == "user:" {
		return redisChannel
	}
	return ""
}

func channelTypeFromWS(wsChannel string) string {
	for i := 0; i < len(wsChannel); i++ {
		if wsChannel[i] == ':' {
			return wsChannel[:i]
		}
	}
	return wsChannel
}

// SnapshotFetcher fetches current order book snapshots from Redis.
type SnapshotFetcher struct {
	rdb *redisclient.Client
}

func NewSnapshotFetcher(rdb *redisclient.Client) *SnapshotFetcher {
	return &SnapshotFetcher{rdb: rdb}
}

func (sf *SnapshotFetcher) FetchOrderBookSnapshot(symbol string) ([]byte, error) {
	ctx := context.Background()
	data, err := sf.rdb.Get(ctx, fmt.Sprintf("orderbook:snapshot:%s", symbol)).Bytes()
	if err != nil {
		return nil, err
	}

	envelope := domain.Message{
		Type:      "orderbook",
		Channel:   "orderbook:" + symbol,
		Data:      json.RawMessage(data),
		Timestamp: time.Now().UnixMilli(),
	}
	return json.Marshal(envelope)
}
