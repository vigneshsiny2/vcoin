package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// ═══════════════════════════════════════════════════════════════════════════
// Position (Futures)
// ═══════════════════════════════════════════════════════════════════════════

type PositionSide string

const (
	PositionSideLong  PositionSide = "long"
	PositionSideShort PositionSide = "short"
)

type PositionStatus string

const (
	PositionStatusOpen       PositionStatus = "open"
	PositionStatusClosed     PositionStatus = "closed"
	PositionStatusLiquidated PositionStatus = "liquidated"
)

type Position struct {
	ID                  uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID              uuid.UUID       `gorm:"type:uuid;not null;index:idx_positions_user_id" json:"user_id"`
	Symbol              string          `gorm:"type:varchar(32);not null;index:idx_positions_symbol" json:"symbol"`
	Side                PositionSide    `gorm:"type:varchar(8);not null" json:"side"`
	MarginType          MarginType      `gorm:"type:varchar(16);not null;default:'isolated'" json:"margin_type"`
	Leverage            int             `gorm:"not null;default:1" json:"leverage"`
	EntryPrice          decimal.Decimal `gorm:"type:numeric(28,8);not null" json:"entry_price"`
	Quantity            decimal.Decimal `gorm:"type:numeric(28,8);not null" json:"quantity"`
	Margin              decimal.Decimal `gorm:"type:numeric(28,8);not null" json:"margin"`
	UnrealizedPnL       decimal.Decimal `gorm:"type:numeric(28,8);not null;default:0" json:"unrealized_pnl"`
	RealizedPnL         decimal.Decimal `gorm:"type:numeric(28,8);not null;default:0" json:"realized_pnl"`
	LiquidationPrice    decimal.Decimal `gorm:"type:numeric(28,8);not null" json:"liquidation_price"`
	MaintenanceMargin   decimal.Decimal `gorm:"type:numeric(28,8);not null" json:"maintenance_margin"`
	Status              PositionStatus  `gorm:"type:varchar(16);not null;default:'open';index:idx_positions_status" json:"status"`
	OpenedAt            time.Time       `gorm:"not null;default:now()" json:"opened_at"`
	ClosedAt            *time.Time      `gorm:"" json:"closed_at,omitempty"`
	UpdatedAt           time.Time       `gorm:"not null;default:now()" json:"updated_at"`
}

func (Position) TableName() string { return "positions" }

// SideFromOrderSide converts an order side to a position side.
func SideFromOrderSide(s Side) PositionSide {
	if s == SideBuy {
		return PositionSideLong
	}
	return PositionSideShort
}

// IsOppositeSide checks if the order side is opposite to the position side.
func (p *Position) IsOppositeSide(orderSide Side) bool {
	return (p.Side == PositionSideLong && orderSide == SideSell) ||
		(p.Side == PositionSideShort && orderSide == SideBuy)
}
