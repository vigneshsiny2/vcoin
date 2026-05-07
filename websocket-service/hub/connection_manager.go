package hub

import (
	"context"
	"log"
	"sync"

	"vcoins/websocket-service/domain"
	"vcoins/websocket-service/internal/metrics"
)

// ConnectionManager manages all active WebSocket connections.
// The Run loop processes register/unregister/broadcast in a single goroutine
// to avoid map race conditions on the hot path.
type ConnectionManager struct {
	clients        map[string]*domain.Client            // clientID → client
	userClients    map[string]map[string]*domain.Client  // userID → clientID → client
	channelClients map[string]map[string]*domain.Client  // channel → clientID → client
	register       chan *domain.Client
	unregister     chan *domain.Client
	broadcast      chan domain.BroadcastMessage
	mu             sync.RWMutex
	maxConns       int
}

func NewConnectionManager(maxConns int) *ConnectionManager {
	return &ConnectionManager{
		clients:        make(map[string]*domain.Client),
		userClients:    make(map[string]map[string]*domain.Client),
		channelClients: make(map[string]map[string]*domain.Client),
		register:       make(chan *domain.Client, 256),
		unregister:     make(chan *domain.Client, 256),
		broadcast:      make(chan domain.BroadcastMessage, 4096),
		maxConns:       maxConns,
	}
}

// Run is the main event loop — must run in a dedicated goroutine.
func (cm *ConnectionManager) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			cm.shutdown()
			return
		case client := <-cm.register:
			cm.handleRegister(client)
		case client := <-cm.unregister:
			cm.handleUnregister(client)
		case msg := <-cm.broadcast:
			cm.handleBroadcast(msg)
		}
	}
}

func (cm *ConnectionManager) handleRegister(client *domain.Client) {
	cm.clients[client.ID] = client
	metrics.ConnectionsTotal.Inc()
	log.Printf("client connected id=%s ip=%s total=%d", client.ID, client.IPAddress, len(cm.clients))
}

func (cm *ConnectionManager) handleUnregister(client *domain.Client) {
	if _, ok := cm.clients[client.ID]; !ok {
		return
	}

	// Remove from all subscribed channels.
	for ch := range client.Subscriptions {
		if subs, ok := cm.channelClients[ch]; ok {
			delete(subs, client.ID)
			if len(subs) == 0 {
				delete(cm.channelClients, ch)
			}
			metrics.ChannelSubscribers.WithLabelValues(ch).Dec()
		}
	}

	// Remove from user map.
	uid := client.GetUserID()
	if uid != "" {
		if userMap, ok := cm.userClients[uid]; ok {
			delete(userMap, client.ID)
			if len(userMap) == 0 {
				delete(cm.userClients, uid)
			}
		}
		metrics.ConnectionsAuthenticated.Dec()
	}

	delete(cm.clients, client.ID)
	close(client.Send)
	metrics.ConnectionsTotal.Dec()
	log.Printf("client disconnected id=%s user=%s total=%d", client.ID, uid, len(cm.clients))
}

func (cm *ConnectionManager) handleBroadcast(msg domain.BroadcastMessage) {
	subs, ok := cm.channelClients[msg.Channel]
	if !ok {
		return
	}

	for _, client := range subs {
		select {
		case client.Send <- msg.Data:
			// Sent successfully.
		default:
			// Client buffer full — slow client.
			metrics.SlowClientDrops.Inc()
			log.Printf("slow client detected id=%s user=%s channel=%s buffer=%d/%d",
				client.ID, client.GetUserID(), msg.Channel, len(client.Send), cap(client.Send))
			// Schedule disconnection (non-blocking).
			go cm.DisconnectSlow(client)
		}
	}
}

// Register queues a client for registration.
func (cm *ConnectionManager) Register(client *domain.Client) {
	cm.register <- client
}

// Unregister queues a client for removal.
func (cm *ConnectionManager) Unregister(client *domain.Client) {
	cm.unregister <- client
}

// BroadcastToChannel sends data to all subscribers of a channel.
func (cm *ConnectionManager) BroadcastToChannel(channel string, data []byte) {
	cm.broadcast <- domain.BroadcastMessage{Channel: channel, Data: data}
}

// Subscribe adds a client to a channel.
func (cm *ConnectionManager) Subscribe(clientID, channel string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	client, ok := cm.clients[clientID]
	if !ok {
		return &domain.WSError{Code: 4001, Message: "client not found"}
	}

	// Private channel auth check.
	if domain.IsPrivateChannel(channel) {
		if !client.IsAuthed() {
			return &domain.WSError{Code: 4003, Message: "authentication required for private channels"}
		}
		channelUser := domain.ExtractUserIDFromChannel(channel)
		if channelUser != client.GetUserID() {
			return &domain.WSError{Code: 4003, Message: "cannot subscribe to another user's channel"}
		}
	}

	if cm.channelClients[channel] == nil {
		cm.channelClients[channel] = make(map[string]*domain.Client)
	}
	cm.channelClients[channel][clientID] = client
	client.Subscriptions[channel] = true

	metrics.ChannelSubscribers.WithLabelValues(channel).Inc()
	return nil
}

// Unsubscribe removes a client from a channel.
func (cm *ConnectionManager) Unsubscribe(clientID, channel string) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	client, ok := cm.clients[clientID]
	if !ok {
		return
	}

	if subs, ok := cm.channelClients[channel]; ok {
		delete(subs, clientID)
		if len(subs) == 0 {
			delete(cm.channelClients, channel)
		}
	}
	delete(client.Subscriptions, channel)
	metrics.ChannelSubscribers.WithLabelValues(channel).Dec()
}

// RegisterUserClient adds a client to the userClients map after auth.
func (cm *ConnectionManager) RegisterUserClient(userID string, client *domain.Client) int {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if cm.userClients[userID] == nil {
		cm.userClients[userID] = make(map[string]*domain.Client)
	}
	cm.userClients[userID][client.ID] = client
	metrics.ConnectionsAuthenticated.Inc()
	return len(cm.userClients[userID])
}

// GetConnectionCount returns total connected clients.
func (cm *ConnectionManager) GetConnectionCount() int {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return len(cm.clients)
}

// GetAuthenticatedCount returns total authenticated connections.
func (cm *ConnectionManager) GetAuthenticatedCount() int {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	count := 0
	for _, m := range cm.userClients {
		count += len(m)
	}
	return count
}

// GetChannelSubscriberCount returns subscriber count for a channel.
func (cm *ConnectionManager) GetChannelSubscriberCount(channel string) int {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return len(cm.channelClients[channel])
}

// GetAllChannelCounts returns all channel subscriber counts.
func (cm *ConnectionManager) GetAllChannelCounts() map[string]int {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	counts := make(map[string]int, len(cm.channelClients))
	for ch, subs := range cm.channelClients {
		counts[ch] = len(subs)
	}
	return counts
}

// GetUserConnectionCount returns connection count for a user.
func (cm *ConnectionManager) GetUserConnectionCount(userID string) int {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return len(cm.userClients[userID])
}

// IsAtCapacity returns true if the max connection limit is reached.
func (cm *ConnectionManager) IsAtCapacity() bool {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return len(cm.clients) >= cm.maxConns
}

// DisconnectSlow sends a close reason and disconnects a slow client.
func (cm *ConnectionManager) DisconnectSlow(client *domain.Client) {
	msg := []byte(`{"type":"error","code":"SLOW_CLIENT","message":"Connection too slow, disconnecting"}`)
	// Try to send the error message.
	select {
	case client.Send <- msg:
	default:
	}
	client.Conn.Close()
	metrics.SlowClientDisconnections.Inc()
}

// TestRegister adds a client directly (for unit tests — bypasses the channel).
func (cm *ConnectionManager) TestRegister(client *domain.Client) {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	cm.clients[client.ID] = client
}

func (cm *ConnectionManager) shutdown() {
	for _, client := range cm.clients {
		close(client.Send)
		client.Conn.Close()
	}
	log.Printf("connection manager shutdown, closed %d connections", len(cm.clients))
}
