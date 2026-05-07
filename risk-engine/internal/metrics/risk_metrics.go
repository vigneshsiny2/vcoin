package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	PositionsMonitored = promauto.NewGauge(prometheus.GaugeOpts{
		Namespace: "risk",
		Name:      "positions_monitored",
		Help:      "Total open positions currently in memory cache",
	})

	LiquidationsTotal = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "risk",
		Name:      "liquidations_total",
		Help:      "Total liquidations executed",
	})

	LiquidationDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Namespace: "risk",
		Name:      "liquidation_duration_seconds",
		Help:      "Time from liquidation trigger to completion",
		Buckets:   prometheus.ExponentialBuckets(0.001, 2, 15),
	})

	InsuranceFundBalance = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "risk",
		Name:      "insurance_fund_balance",
		Help:      "Insurance fund balance by currency",
	}, []string{"currency"})

	AtRiskPositions = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "risk",
		Name:      "at_risk_positions",
		Help:      "Number of at-risk positions by symbol",
	}, []string{"symbol"})

	MarginCallPositions = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "risk",
		Name:      "margin_call_positions",
		Help:      "Number of margin-call positions by symbol",
	}, []string{"symbol"})

	ADLEventsTotal = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "risk",
		Name:      "adl_events_total",
		Help:      "Total ADL events triggered",
	})

	FundingFeesCollected = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "risk",
		Name:      "funding_fees_collected",
		Help:      "Total funding fees collected (USDT)",
	})

	PriceUpdateLatency = promauto.NewHistogram(prometheus.HistogramOpts{
		Namespace: "risk",
		Name:      "price_update_latency_seconds",
		Help:      "Latency from price update to margin check completion",
		Buckets:   prometheus.ExponentialBuckets(0.0001, 2, 15),
	})
)
