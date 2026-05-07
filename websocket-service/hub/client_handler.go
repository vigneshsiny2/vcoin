package hub

import (
	"encoding/json"
	"log"
	"time"

	"github.com/gorilla/websocket"

	"vcoins/websocket-service/domain"
	"vcoins/websocket-service/internal/metrics"
)

// ReadPump pumps messages from the WebSocket connection to the hub.
// Runs in a dedicated goroutine per client.
func ReadPump(client *domain.Client, cm *ConnectionManager, authHandler *AuthHandler, subHandler *SubscriptionHandler) {
	defer func() {
		cm.Unregister(client)
		client.Conn.Close()
	}()

	client.Conn.SetReadLimit(domain.MaxMessageSize)
	client.Conn.SetReadDeadline(time.Now().Add(domain.PongWait))
	client.Conn.SetPongHandler(func(string) error {
		client.Conn.SetReadDeadline(time.Now().Add(domain.PongWait))
		client.LastPingAt = time.Now().UTC()
		return nil
	})

	// Auth timeout — disconnect if not authenticated within 30s.
	// Only enforce if the service requires auth for all connections.
	// For now, unauthenticated clients can still use public channels.

	for {
		_, raw, err := client.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Printf("read error client=%s: %v", client.ID, err)
			}
			return
		}

		metrics.MessagesReceived.Inc()

		// Parse the method field to route the message.
		var envelope struct {
			Method string `json:"method"`
		}
		if err := json.Unmarshal(raw, &envelope); err != nil {
			sendError(client, "", 4000, "invalid JSON")
			continue
		}

		switch envelope.Method {
		case "auth":
			var req domain.AuthRequest
			if err := json.Unmarshal(raw, &req); err != nil {
				sendError(client, "", 4000, "invalid auth request")
				continue
			}
			authHandler.HandleAuth(client, req)

		case "subscribe":
			var req domain.SubscribeRequest
			if err := json.Unmarshal(raw, &req); err != nil {
				sendError(client, "", 4000, "invalid subscribe request")
				continue
			}
			subHandler.HandleSubscribe(client, req)

		case "unsubscribe":
			var req domain.SubscribeRequest
			if err := json.Unmarshal(raw, &req); err != nil {
				sendError(client, "", 4000, "invalid unsubscribe request")
				continue
			}
			subHandler.HandleUnsubscribe(client, req)

		case "ping":
			pong, _ := json.Marshal(domain.Message{Type: "pong", Timestamp: time.Now().UnixMilli()})
			select {
			case client.Send <- pong:
			default:
			}

		default:
			sendError(client, "", 4002, "unknown method: "+envelope.Method)
		}
	}
}

// WritePump pumps messages from the send channel to the WebSocket connection.
// Runs in a dedicated goroutine per client.
func WritePump(client *domain.Client) {
	ticker := time.NewTicker(domain.PingInterval)
	defer func() {
		ticker.Stop()
		client.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-client.Send:
			client.Conn.SetWriteDeadline(time.Now().Add(domain.WriteWait))
			if !ok {
				// Channel closed — hub disconnected us.
				client.Conn.WriteMessage(websocket.CloseMessage,
					websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
				return
			}

			w, err := client.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Batch: drain pending messages from send channel in same write cycle.
			// This reduces syscalls significantly under load.
			n := len(client.Send)
			for i := 0; i < n; i++ {
				w.Write([]byte("\n"))
				w.Write(<-client.Send)
			}

			if err := w.Close(); err != nil {
				return
			}

			metrics.MessagesSent.Add(float64(1 + n))

		case <-ticker.C:
			client.Conn.SetWriteDeadline(time.Now().Add(domain.WriteWait))
			if err := client.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func sendError(client *domain.Client, id string, code int, msg string) {
	resp := domain.AuthResponse{
		ID:    id,
		Type:  "error",
		Error: &domain.WSError{Code: code, Message: msg},
	}
	data, _ := json.Marshal(resp)
	select {
	case client.Send <- data:
	default:
	}
}
