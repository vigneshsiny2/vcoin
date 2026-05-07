package domain

import (
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const (
	// SendBufferSize is the per-client outbound message buffer.
	SendBufferSize = 256

	// MaxMessageSize is the maximum inbound message size (1 KB).
	MaxMessageSize = 1024

	// PingInterval is how often the server sends pings.
	PingInterval = 30 * time.Second

	// PongWait is how long to wait for a pong before considering dead.
	PongWait = 60 * time.Second

	// WriteWait is the write deadline for a single message.
	WriteWait = 10 * time.Second

	// AuthTimeout — kick unauthenticated clients after 30s.
	AuthTimeout = 30 * time.Second
)

// ═══════════════════════════════════════════════════════════════════════════
// Client
// ═══════════════════════════════════════════════════════════════════════════

// Client represents a single WebSocket connection.
type Client struct {
	ID              string
	UserID          string // empty until authenticated
	Conn            *websocket.Conn
	Send            chan []byte
	Subscriptions   map[string]bool
	IsAuthenticated bool
	ConnectedAt     time.Time
	LastPingAt      time.Time
	IPAddress       string
	UserAgent       string
	mu              sync.RWMutex
}

func NewClient(conn *websocket.Conn, ip, userAgent string) *Client {
	return &Client{
		ID:            uuid.New().String(),
		Conn:          conn,
		Send:          make(chan []byte, SendBufferSize),
		Subscriptions: make(map[string]bool),
		ConnectedAt:   time.Now().UTC(),
		LastPingAt:    time.Now().UTC(),
		IPAddress:     ip,
		UserAgent:     userAgent,
	}
}

func (c *Client) SetAuthenticated(userID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.UserID = userID
	c.IsAuthenticated = true
}

func (c *Client) GetUserID() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.UserID
}

func (c *Client) IsAuthed() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.IsAuthenticated
}

// SendBufferUsage returns the fill ratio of the send buffer (0.0–1.0).
func (c *Client) SendBufferUsage() float64 {
	return float64(len(c.Send)) / float64(cap(c.Send))
}

// ═══════════════════════════════════════════════════════════════════════════
// Messages
// ═══════════════════════════════════════════════════════════════════════════

type Message struct {
	Type      string      `json:"type"`
	Channel   string      `json:"channel,omitempty"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp int64       `json:"timestamp"`
}

type SubscribeRequest struct {
	Method string   `json:"method"`
	Params []string `json:"params"`
	ID     string   `json:"id"`
}

type SubscribeResponse struct {
	ID     string   `json:"id"`
	Result []string `json:"result,omitempty"`
	Error  *WSError `json:"error,omitempty"`
}

type AuthRequest struct {
	Method string         `json:"method"`
	Params AuthParams     `json:"params"`
	ID     string         `json:"id"`
}

type AuthParams struct {
	Token string `json:"token"`
}

type AuthResponse struct {
	ID     string  `json:"id"`
	Type   string  `json:"type"`
	Result string  `json:"result"`
	UserID string  `json:"user_id,omitempty"`
	Error  *WSError `json:"error,omitempty"`
}

type WSError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// BroadcastMessage is sent from Redis subscriber to the hub.
type BroadcastMessage struct {
	Channel string
	Data    []byte
}

// ═══════════════════════════════════════════════════════════════════════════
// Channel Conventions
// ═══════════════════════════════════════════════════════════════════════════

const (
	ChannelPrefixOrderBook    = "orderbook:"
	ChannelPrefixTrades       = "trades:"
	ChannelPrefixTicker       = "ticker:"
	ChannelTickerAll          = "ticker:all"
	ChannelPrefixUserOrders   = "user:orders:"
	ChannelPrefixUserPositions = "user:positions:"
	ChannelPrefixUserBalance  = "user:balance:"
	ChannelPrefixUserNotify   = "user:notifications:"
)

// IsPrivateChannel returns true if the channel requires authentication.
func IsPrivateChannel(channel string) bool {
	return len(channel) > 5 && channel[:5] == "user:"
}

// ExtractUserIDFromChannel extracts userID from a private channel name.
func ExtractUserIDFromChannel(channel string) string {
	// user:orders:abc123 → abc123
	// user:positions:abc123 → abc123
	parts := splitChannel(channel)
	if len(parts) >= 3 {
		return parts[2]
	}
	return ""
}

func splitChannel(ch string) []string {
	var parts []string
	start := 0
	for i := 0; i < len(ch); i++ {
		if ch[i] == ':' {
			parts = append(parts, ch[start:i])
			start = i + 1
		}
	}
	parts = append(parts, ch[start:])
	return parts
}
