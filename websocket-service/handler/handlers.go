package handler

import (
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"vcoins/websocket-service/domain"
	"vcoins/websocket-service/hub"
	"vcoins/websocket-service/internal/metrics"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:   1024,
	WriteBufferSize:  4096,
	HandshakeTimeout: 10 * time.Second,
	CheckOrigin: func(r *http.Request) bool {
		// In production, validate against an allowed origins list.
		return true
	},
}

// IPRateLimiter tracks connection attempts per IP.
type IPRateLimiter struct {
	mu    sync.Mutex
	conns map[string][]time.Time
}

func NewIPRateLimiter() *IPRateLimiter {
	return &IPRateLimiter{conns: make(map[string][]time.Time)}
}

func (rl *IPRateLimiter) Allow(ip string, maxPerMinute int) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := time.Now()
	cutoff := now.Add(-1 * time.Minute)
	var recent []time.Time
	for _, t := range rl.conns[ip] {
		if t.After(cutoff) {
			recent = append(recent, t)
		}
	}
	if len(recent) >= maxPerMinute {
		return false
	}
	rl.conns[ip] = append(recent, now)
	return true
}

// WebSocketHandler handles the HTTP → WebSocket upgrade.
type WebSocketHandler struct {
	hub         *hub.ConnectionManager
	authHandler *hub.AuthHandler
	subHandler  *hub.SubscriptionHandler
	rateLimiter *IPRateLimiter
}

func NewWebSocketHandler(
	h *hub.ConnectionManager,
	auth *hub.AuthHandler,
	sub *hub.SubscriptionHandler,
) *WebSocketHandler {
	return &WebSocketHandler{
		hub: h, authHandler: auth, subHandler: sub,
		rateLimiter: NewIPRateLimiter(),
	}
}

// HandleUpgrade processes a WebSocket upgrade request.
func (wh *WebSocketHandler) HandleUpgrade(c *gin.Context) {
	// Connection limit.
	if wh.hub.IsAtCapacity() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "max connections reached"})
		metrics.UpgradeErrors.Inc()
		return
	}

	// Rate limit.
	ip := extractIP(c.Request)
	if !wh.rateLimiter.Allow(ip, 10) {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many connections from this IP"})
		metrics.UpgradeErrors.Inc()
		return
	}

	// Upgrade to WebSocket.
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		metrics.UpgradeErrors.Inc()
		return
	}

	client := domain.NewClient(conn, ip, c.GetHeader("User-Agent"))
	wh.hub.Register(client)
	metrics.UpgradeTotal.Inc()

	// Start per-client goroutines.
	go hub.WritePump(client)
	go hub.ReadPump(client, wh.hub, wh.authHandler, wh.subHandler)
}

func extractIP(r *http.Request) string {
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	xrip := r.Header.Get("X-Real-IP")
	if xrip != "" {
		return xrip
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	return host
}

// HealthHandler returns service health status.
type HealthHandler struct {
	hub       *hub.ConnectionManager
	startTime time.Time
	redisOk   func() bool
}

func NewHealthHandler(h *hub.ConnectionManager, redisOk func() bool) *HealthHandler {
	return &HealthHandler{hub: h, startTime: time.Now().UTC(), redisOk: redisOk}
}

func (hh *HealthHandler) Health(c *gin.Context) {
	redisStatus := "connected"
	if !hh.redisOk() {
		redisStatus = "disconnected"
	}
	c.JSON(http.StatusOK, gin.H{
		"status":        "ok",
		"connections":   hh.hub.GetConnectionCount(),
		"authenticated": hh.hub.GetAuthenticatedCount(),
		"uptime":        int(time.Since(hh.startTime).Seconds()),
		"redis":         redisStatus,
		"timestamp":     time.Now().UnixMilli(),
	})
}

func (hh *HealthHandler) ChannelStatus(c *gin.Context) {
	counts := hh.hub.GetAllChannelCounts()
	topChannels := make(map[string]int)
	for ch, count := range counts {
		if count > 0 {
			topChannels[ch] = count
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"channels":  topChannels,
		"total":     len(counts),
		"timestamp": time.Now().UnixMilli(),
	})
}

// RegisterRoutes registers all HTTP routes.
func RegisterRoutes(r *gin.Engine, ws *WebSocketHandler, health *HealthHandler) {
	r.GET("/ws", ws.HandleUpgrade)
	r.GET("/health", health.Health)
	r.GET("/status/channels", health.ChannelStatus)

	// Prometheus metrics served by default at /metrics via promhttp.
	// Registered in main.go.

	fmt.Println("routes registered: /ws /health /status/channels /metrics")
}
