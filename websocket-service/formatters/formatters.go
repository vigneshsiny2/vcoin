package formatters

import (
	"encoding/json"
	"time"

	"vcoins/websocket-service/domain"
)

// OrderBookSnapshot represents L2 order book data.
type OrderBookSnapshot struct {
	Symbol       string     `json:"symbol"`
	Bids         [][]string `json:"bids"` // [price, qty]
	Asks         [][]string `json:"asks"`
	LastUpdateID int64      `json:"lastUpdateId"`
}

func FormatOrderBookMessage(snap OrderBookSnapshot) []byte {
	msg := domain.Message{
		Type:    "orderbook",
		Channel: "orderbook:" + snap.Symbol,
		Data:    snap,
		Timestamp: time.Now().UnixMilli(),
	}
	data, _ := json.Marshal(msg)
	return data
}

// Ticker represents a 24h ticker summary.
type Ticker struct {
	Symbol         string `json:"symbol"`
	LastPrice      string `json:"lastPrice"`
	BidPrice       string `json:"bidPrice"`
	AskPrice       string `json:"askPrice"`
	Volume24h      string `json:"volume24h"`
	PriceChange24h string `json:"priceChange24h"`
	High24h        string `json:"high24h"`
	Low24h         string `json:"low24h"`
}

func FormatTickerMessage(t Ticker) []byte {
	msg := domain.Message{
		Type:    "ticker",
		Channel: "ticker:" + t.Symbol,
		Data:    t,
		Timestamp: time.Now().UnixMilli(),
	}
	data, _ := json.Marshal(msg)
	return data
}

// Trade represents a single public trade.
type Trade struct {
	Symbol    string `json:"symbol"`
	Price     string `json:"price"`
	Quantity  string `json:"quantity"`
	Side      string `json:"side"`
	Timestamp int64  `json:"timestamp"`
}

func FormatTradeMessage(t Trade) []byte {
	msg := domain.Message{
		Type:    "trade",
		Channel: "trades:" + t.Symbol,
		Data:    t,
		Timestamp: time.Now().UnixMilli(),
	}
	data, _ := json.Marshal(msg)
	return data
}

// Order update (private).
type OrderUpdate struct {
	Type  string      `json:"type"`  // order.filled, order.cancelled, etc.
	Order interface{} `json:"order"` // full order object
}

func FormatOrderUpdate(userID string, orderType string, order interface{}) []byte {
	msg := domain.Message{
		Type:    orderType,
		Channel: "user:orders:" + userID,
		Data:    order,
		Timestamp: time.Now().UnixMilli(),
	}
	data, _ := json.Marshal(msg)
	return data
}

// Position update (private).
func FormatPositionUpdate(userID string, posType string, position interface{}) []byte {
	msg := domain.Message{
		Type:    posType,
		Channel: "user:positions:" + userID,
		Data:    position,
		Timestamp: time.Now().UnixMilli(),
	}
	data, _ := json.Marshal(msg)
	return data
}
