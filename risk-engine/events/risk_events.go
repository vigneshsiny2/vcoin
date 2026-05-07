package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/shopspring/decimal"
)

// Topics
const (
	TopicPositionAtRisk    = "risk.position.atrisk"
	TopicMarginCall        = "risk.margincall"
	TopicLiquidation       = "risk.liquidation"
	TopicADL               = "risk.adl"
	TopicFundingFee        = "risk.funding"
	TopicInsuranceFund     = "risk.insurance"
	TopicRiskParamsUpdated = "risk.params.updated"
)

// Event structs

type PositionAtRisk struct {
	UserID      string          `json:"user_id"`
	Symbol      string          `json:"symbol"`
	MarginRatio decimal.Decimal `json:"margin_ratio"`
	Timestamp   time.Time       `json:"timestamp"`
}

type MarginCallTriggered struct {
	UserID      string          `json:"user_id"`
	Symbol      string          `json:"symbol"`
	MarginRatio decimal.Decimal `json:"margin_ratio"`
	Timestamp   time.Time       `json:"timestamp"`
}

type LiquidationExecuted struct {
	PositionID        string          `json:"position_id"`
	UserID            string          `json:"user_id"`
	Symbol            string          `json:"symbol"`
	LiquidationPrice  decimal.Decimal `json:"liquidation_price"`
	LossAmount        decimal.Decimal `json:"loss_amount"`
	InsuranceFundUsed decimal.Decimal `json:"insurance_fund_used"`
	Timestamp         time.Time       `json:"timestamp"`
}

type ADLTriggered struct {
	LiquidatedPositionID string          `json:"liquidated_position_id"`
	CounterpartyUserID   string          `json:"counterparty_user_id"`
	Symbol               string          `json:"symbol"`
	Quantity             decimal.Decimal `json:"quantity"`
	ADLPrice             decimal.Decimal `json:"adl_price"`
	Timestamp            time.Time       `json:"timestamp"`
}

type FundingFeeCharged struct {
	UserID    string          `json:"user_id"`
	Symbol    string          `json:"symbol"`
	FeeAmount decimal.Decimal `json:"fee_amount"`
	Direction string          `json:"direction"`
	Rate      decimal.Decimal `json:"rate"`
	Timestamp time.Time       `json:"timestamp"`
}

type InsuranceFundUpdated struct {
	Currency   string          `json:"currency"`
	Amount     decimal.Decimal `json:"amount"`
	Direction  string          `json:"direction"`
	NewBalance decimal.Decimal `json:"new_balance"`
	Timestamp  time.Time       `json:"timestamp"`
}

// RiskEventPublisher interface.
type RiskEventPublisher interface {
	PublishAtRisk(ctx context.Context, evt PositionAtRisk) error
	PublishMarginCall(ctx context.Context, evt MarginCallTriggered) error
	PublishLiquidation(ctx context.Context, evt LiquidationExecuted) error
	PublishADL(ctx context.Context, evt ADLTriggered) error
	PublishFundingFee(ctx context.Context, evt FundingFeeCharged) error
	PublishInsuranceFund(ctx context.Context, evt InsuranceFundUpdated) error
	Close() error
}

// Kafka implementation.
type kafkaRiskPublisher struct{ writer *kafka.Writer }

func NewKafkaRiskPublisher(brokers []string) RiskEventPublisher {
	return &kafkaRiskPublisher{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Balancer:     &kafka.LeastBytes{},
			BatchTimeout: 10 * time.Millisecond,
			Async:        true,
		},
	}
}

func (p *kafkaRiskPublisher) publish(ctx context.Context, topic, key string, evt interface{}) error {
	val, err := json.Marshal(evt)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	return p.writer.WriteMessages(ctx, kafka.Message{Topic: topic, Key: []byte(key), Value: val})
}

func (p *kafkaRiskPublisher) PublishAtRisk(ctx context.Context, e PositionAtRisk) error {
	return p.publish(ctx, TopicPositionAtRisk, e.UserID, e)
}
func (p *kafkaRiskPublisher) PublishMarginCall(ctx context.Context, e MarginCallTriggered) error {
	return p.publish(ctx, TopicMarginCall, e.UserID, e)
}
func (p *kafkaRiskPublisher) PublishLiquidation(ctx context.Context, e LiquidationExecuted) error {
	return p.publish(ctx, TopicLiquidation, e.PositionID, e)
}
func (p *kafkaRiskPublisher) PublishADL(ctx context.Context, e ADLTriggered) error {
	return p.publish(ctx, TopicADL, e.CounterpartyUserID, e)
}
func (p *kafkaRiskPublisher) PublishFundingFee(ctx context.Context, e FundingFeeCharged) error {
	return p.publish(ctx, TopicFundingFee, e.UserID, e)
}
func (p *kafkaRiskPublisher) PublishInsuranceFund(ctx context.Context, e InsuranceFundUpdated) error {
	return p.publish(ctx, TopicInsuranceFund, e.Currency, e)
}
func (p *kafkaRiskPublisher) Close() error { return p.writer.Close() }

// Noop for testing.
type NoopRiskPublisher struct{}

func NewNoopRiskPublisher() RiskEventPublisher                                    { return &NoopRiskPublisher{} }
func (n *NoopRiskPublisher) PublishAtRisk(context.Context, PositionAtRisk) error  { return nil }
func (n *NoopRiskPublisher) PublishMarginCall(context.Context, MarginCallTriggered) error { return nil }
func (n *NoopRiskPublisher) PublishLiquidation(context.Context, LiquidationExecuted) error { return nil }
func (n *NoopRiskPublisher) PublishADL(context.Context, ADLTriggered) error       { return nil }
func (n *NoopRiskPublisher) PublishFundingFee(context.Context, FundingFeeCharged) error { return nil }
func (n *NoopRiskPublisher) PublishInsuranceFund(context.Context, InsuranceFundUpdated) error { return nil }
func (n *NoopRiskPublisher) Close() error                                         { return nil }
