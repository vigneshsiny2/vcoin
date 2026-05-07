package hub

import (
	"encoding/json"
	"regexp"

	"vcoins/websocket-service/domain"
)

var validChannelPattern = regexp.MustCompile(`^(orderbook|trades|ticker|user:(orders|positions|balance|notifications)):[A-Za-z0-9_-]+$|^ticker:all$`)

// SubscriptionHandler processes subscribe/unsubscribe requests.
type SubscriptionHandler struct {
	hub           *ConnectionManager
	snapshotFetch SnapshotFetcher
}

// SnapshotFetcher retrieves current data for immediate send on subscribe.
type SnapshotFetcher interface {
	FetchOrderBookSnapshot(symbol string) ([]byte, error)
}

func NewSubscriptionHandler(hub *ConnectionManager, sf SnapshotFetcher) *SubscriptionHandler {
	return &SubscriptionHandler{hub: hub, snapshotFetch: sf}
}

// HandleSubscribe subscribes a client to the requested channels.
func (sh *SubscriptionHandler) HandleSubscribe(client *domain.Client, req domain.SubscribeRequest) {
	var subscribed []string
	var lastErr *domain.WSError

	for _, channel := range req.Params {
		if !validChannelPattern.MatchString(channel) {
			lastErr = &domain.WSError{Code: 4020, Message: "invalid channel: " + channel}
			continue
		}

		if err := sh.hub.Subscribe(client.ID, channel); err != nil {
			if wsErr, ok := err.(*domain.WSError); ok {
				lastErr = wsErr
			}
			continue
		}

		subscribed = append(subscribed, channel)

		// Send snapshot for orderbook channels.
		if len(channel) > len(domain.ChannelPrefixOrderBook) &&
			channel[:len(domain.ChannelPrefixOrderBook)] == domain.ChannelPrefixOrderBook {
			sh.sendSnapshot(client, channel)
		}
	}

	resp := domain.SubscribeResponse{
		ID:     req.ID,
		Result: subscribed,
		Error:  lastErr,
	}
	data, _ := json.Marshal(resp)
	select {
	case client.Send <- data:
	default:
	}
}

// HandleUnsubscribe unsubscribes a client from the requested channels.
func (sh *SubscriptionHandler) HandleUnsubscribe(client *domain.Client, req domain.SubscribeRequest) {
	var unsubscribed []string

	for _, channel := range req.Params {
		sh.hub.Unsubscribe(client.ID, channel)
		unsubscribed = append(unsubscribed, channel)
	}

	resp := domain.SubscribeResponse{
		ID:     req.ID,
		Result: unsubscribed,
	}
	data, _ := json.Marshal(resp)
	select {
	case client.Send <- data:
	default:
	}
}

func (sh *SubscriptionHandler) sendSnapshot(client *domain.Client, channel string) {
	if sh.snapshotFetch == nil {
		return
	}

	symbol := channel[len(domain.ChannelPrefixOrderBook):]
	snapshot, err := sh.snapshotFetch.FetchOrderBookSnapshot(symbol)
	if err != nil {
		return
	}

	select {
	case client.Send <- snapshot:
	default:
	}
}
