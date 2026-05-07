package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	ConnectionsTotal = promauto.NewGauge(prometheus.GaugeOpts{
		Namespace: "ws", Name: "connections_total",
		Help: "Active WebSocket connections",
	})

	ConnectionsAuthenticated = promauto.NewGauge(prometheus.GaugeOpts{
		Namespace: "ws", Name: "connections_authenticated",
		Help: "Authenticated WebSocket connections",
	})

	MessagesSent = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "ws", Name: "messages_sent_total",
		Help: "Total messages sent to clients",
	})

	MessagesReceived = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "ws", Name: "messages_received_total",
		Help: "Total messages received from clients",
	})

	SlowClientDrops = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "ws", Name: "slow_client_drops_total",
		Help: "Messages dropped due to slow clients",
	})

	SlowClientDisconnections = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "ws", Name: "slow_client_disconnections_total",
		Help: "Clients disconnected for being too slow",
	})

	ChannelSubscribers = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "ws", Name: "channel_subscribers",
		Help: "Subscribers per channel",
	}, []string{"channel"})

	BroadcastDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Namespace: "ws", Name: "broadcast_duration_seconds",
		Help:    "Time to broadcast to all channel subscribers",
		Buckets: prometheus.ExponentialBuckets(0.00001, 2, 15),
	})

	MessageSizeBytes = promauto.NewHistogram(prometheus.HistogramOpts{
		Namespace: "ws", Name: "message_size_bytes",
		Help:    "WebSocket message sizes",
		Buckets: prometheus.ExponentialBuckets(64, 2, 12),
	})

	AuthSuccesses = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "ws", Name: "auth_success_total",
		Help: "Successful authentications",
	})

	AuthFailures = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "ws", Name: "auth_failure_total",
		Help: "Failed authentications",
	})

	UpgradeTotal = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "ws", Name: "upgrade_total",
		Help: "Total WebSocket upgrades",
	})

	UpgradeErrors = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "ws", Name: "upgrade_errors_total",
		Help: "Failed WebSocket upgrades",
	})
)
