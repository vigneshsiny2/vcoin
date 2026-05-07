package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

// OrderUpdatePublisher pushes real-time order/position updates to user's private channel.
type OrderUpdatePublisher struct {
	rdb *redis.Client
}

func NewOrderUpdatePublisher(rdb *redis.Client) *OrderUpdatePublisher {
	return &OrderUpdatePublisher{rdb: rdb}
}

type wsMessage struct {
	Type      string      `json:"type"`
	Data      interface{} `json:"data"`
	Timestamp int64       `json:"timestamp"`
}

// PublishOrderUpdate sends an update to the user's private WebSocket channel.
func (p *OrderUpdatePublisher) PublishOrderUpdate(userID, msgType string, data interface{}) {
	msg := wsMessage{
		Type:      msgType,
		Data:      data,
		Timestamp: time.Now().UnixMilli(),
	}
	payload, err := json.Marshal(msg)
	if err != nil {
		return
	}
	channel := "user:orders:" + userID
	p.rdb.Publish(context.Background(), channel, payload)
}
