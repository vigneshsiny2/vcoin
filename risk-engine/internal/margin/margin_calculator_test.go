package margin_test

import (
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"vcoins/risk-engine/domain"
	"vcoins/risk-engine/internal/cache"
	"vcoins/risk-engine/internal/margin"
)

var calc = margin.NewCalculator()

func longPos(entry int64, qty int64, leverage int) domain.Position {
	return domain.Position{
		ID: uuid.New(), UserID: uuid.New(), Symbol: "BTCUSDT",
		Side: domain.PositionSideLong, MarginType: domain.MarginTypeIsolated,
		Leverage: leverage, EntryPrice: decimal.NewFromInt(entry),
		Quantity: decimal.NewFromInt(qty),
		Margin:   decimal.NewFromInt(entry * qty / int64(leverage)),
	}
}

func shortPos(entry int64, qty int64, leverage int) domain.Position {
	p := longPos(entry, qty, leverage)
	p.Side = domain.PositionSideShort
	return p
}

var riskBTC = domain.RiskParameters{
	Symbol: "BTCUSDT", MaxLeverage: 125,
	MaintenanceMarginRate: decimal.NewFromFloat(0.004),
	InitialMarginRate:     decimal.NewFromFloat(0.008),
	LiquidationFeeRate:    decimal.NewFromFloat(0.0005),
}

// ═══════════════════════════════════════════════════════════════════════════
// 1. Liquidation Price
// ═══════════════════════════════════════════════════════════════════════════

func TestLiquidationPrice_Long(t *testing.T) {
	pos := longPos(65000, 1, 10)
	// liqPrice = 65000 × (1 - 0.1 + 0.004) = 65000 × 0.904 = 58760
	liq := calc.CalculateLiquidationPrice(pos, riskBTC)
	expected := decimal.NewFromInt(58760)
	if !liq.Equal(expected) {
		t.Errorf("long liq = %s, want %s", liq.StringFixed(2), expected.StringFixed(2))
	}
}

func TestLiquidationPrice_Short(t *testing.T) {
	pos := shortPos(65000, 1, 10)
	// liqPrice = 65000 × (1 + 0.1 - 0.004) = 65000 × 1.096 = 71240
	liq := calc.CalculateLiquidationPrice(pos, riskBTC)
	expected := decimal.NewFromInt(71240)
	if !liq.Equal(expected) {
		t.Errorf("short liq = %s, want %s", liq.StringFixed(2), expected.StringFixed(2))
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// 2. Bankruptcy Price
// ═══════════════════════════════════════════════════════════════════════════

func TestBankruptcyPrice_Long(t *testing.T) {
	pos := longPos(65000, 1, 10)
	// bankruptcyPrice = 65000 × (1 - 0.1) = 58500
	bp := calc.CalculateBankruptcyPrice(pos)
	expected := decimal.NewFromInt(58500)
	if !bp.Equal(expected) {
		t.Errorf("long bankruptcy = %s, want %s", bp.StringFixed(2), expected.StringFixed(2))
	}
}

func TestBankruptcyPrice_Short(t *testing.T) {
	pos := shortPos(65000, 1, 10)
	// bankruptcyPrice = 65000 × (1 + 0.1) = 71500
	bp := calc.CalculateBankruptcyPrice(pos)
	expected := decimal.NewFromInt(71500)
	if !bp.Equal(expected) {
		t.Errorf("short bankruptcy = %s, want %s", bp.StringFixed(2), expected.StringFixed(2))
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// 3. Margin Ratio Thresholds
// ═══════════════════════════════════════════════════════════════════════════

func TestMarginInfo_SafePosition(t *testing.T) {
	pos := longPos(65000, 1, 10)
	info := calc.CalculateMarginInfo(pos, decimal.NewFromInt(65000), riskBTC, decimal.Zero)
	if info.IsAtRisk || info.IsMarginCall || info.IsLiquidatable {
		t.Error("position at entry price should be safe")
	}
}

func TestMarginInfo_AtRisk(t *testing.T) {
	pos := longPos(65000, 1, 10) // margin = 6500
	// Move price so marginRatio > 0.70
	// maintenanceMargin = qty * price * 0.004
	// marginBalance = margin + (price - 65000) * 1
	// marginRatio = mm / marginBalance
	// At $59,600: mm=238.4, upnl=-5400, marginBalance=6500-5400=1100, ratio=238.4/1100≈0.217 -- not yet
	// Need: mm/marginBalance >= 0.70 → marginBalance <= mm/0.70
	// At liq boundary: mm=qty*price*0.004, marginBalance=6500+(price-65000)
	// For at-risk: let's try price = 59,000
	// mm = 1 * 59000 * 0.004 = 236, upnl = -6000, mb = 6500-6000=500, ratio = 236/500 = 0.472
	// Try price = 58,900: mm=235.6, upnl=-6100, mb=400, ratio=235.6/400=0.589
	// Try price = 58,850: mm=235.4, upnl=-6150, mb=350, ratio=235.4/350=0.673
	// Try price = 58,820: mm=235.28, upnl=-6180, mb=320, ratio=235.28/320=0.735 → at risk!
	info := calc.CalculateMarginInfo(pos, decimal.NewFromInt(58820), riskBTC, decimal.Zero)
	if !info.IsAtRisk {
		t.Errorf("should be at risk, marginRatio=%s", info.MarginRatio.StringFixed(4))
	}
	if info.IsLiquidatable {
		t.Error("should not be liquidatable yet")
	}
}

func TestMarginInfo_Liquidatable(t *testing.T) {
	pos := longPos(65000, 1, 10) // margin = 6500
	// At liq price (~58760):
	// mm = 58760 * 0.004 = 235.04, upnl = -6240, mb = 6500-6240=260, ratio=235.04/260=0.904
	// Still not 1.0. Try lower.
	// At 58700: mm=234.8, upnl=-6300, mb=200, ratio=234.8/200=1.174 → liquidatable!
	info := calc.CalculateMarginInfo(pos, decimal.NewFromInt(58700), riskBTC, decimal.Zero)
	if !info.IsLiquidatable {
		t.Errorf("should be liquidatable, marginRatio=%s", info.MarginRatio.StringFixed(4))
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// 4. Insurance Fund Cover Calculation
// ═══════════════════════════════════════════════════════════════════════════

func TestLiquidationLoss(t *testing.T) {
	pos := longPos(65000, 1, 10)
	liqPrice := decimal.NewFromInt(58760)
	loss, fee := calc.CalculateLiquidationLoss(pos, liqPrice, riskBTC.LiquidationFeeRate)
	// loss = (58760 - 65000) * 1 = -6240 (user's loss)
	// fee = 1 * 58760 * 0.0005 = 29.38
	expectedLoss := decimal.NewFromInt(-6240)
	if !loss.Equal(expectedLoss) {
		t.Errorf("loss = %s, want %s", loss.StringFixed(2), expectedLoss.StringFixed(2))
	}
	expectedFee := decimal.NewFromFloat(29.38)
	if !fee.Equal(expectedFee) {
		t.Errorf("fee = %s, want %s", fee.StringFixed(2), expectedFee.StringFixed(2))
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// 5. ADL Ranking
// ═══════════════════════════════════════════════════════════════════════════

func TestADLRanking_HighestProfitFirst(t *testing.T) {
	positions := []domain.Position{
		{ID: uuid.New(), Symbol: "BTCUSDT", Side: domain.PositionSideLong, Leverage: 10, EntryPrice: decimal.NewFromInt(60000), Quantity: decimal.NewFromInt(1)},
		{ID: uuid.New(), Symbol: "BTCUSDT", Side: domain.PositionSideLong, Leverage: 50, EntryPrice: decimal.NewFromInt(62000), Quantity: decimal.NewFromInt(1)},
		{ID: uuid.New(), Symbol: "BTCUSDT", Side: domain.PositionSideLong, Leverage: 20, EntryPrice: decimal.NewFromInt(55000), Quantity: decimal.NewFromInt(1)},
	}
	prices := map[string]decimal.Decimal{"BTCUSDT": decimal.NewFromInt(67000)}

	ranked := calc.CalculateADLRanking(positions, prices, 125)

	if len(ranked) != 3 {
		t.Fatalf("expected 3 ranked, got %d", len(ranked))
	}

	// Position 3 (entry 55000, lev 20) should rank highest:
	// pnl=12000, notional=55000, profitRatio=0.218, levRatio=20/125=0.16, score=0.0349
	// Position 2 (entry 62000, lev 50):
	// pnl=5000, notional=62000, profitRatio=0.081, levRatio=50/125=0.40, score=0.0323
	// Position 1 (entry 60000, lev 10):
	// pnl=7000, notional=60000, profitRatio=0.117, levRatio=10/125=0.08, score=0.0093

	if ranked[0].Rank != 1 {
		t.Error("first ranked should have rank 1")
	}
	// Verify descending order.
	for i := 1; i < len(ranked); i++ {
		if ranked[i].ADLScore.GreaterThan(ranked[i-1].ADLScore) {
			t.Errorf("rank %d score %s > rank %d score %s", i+1, ranked[i].ADLScore.StringFixed(6), i, ranked[i-1].ADLScore.StringFixed(6))
		}
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// 6. Funding Fee (Pay + Receive)
// ═══════════════════════════════════════════════════════════════════════════

func TestFundingFee_LongPaysOnPositiveRate(t *testing.T) {
	pos := longPos(65000, 2, 10)
	pos.Symbol = "ETHUSDT"
	mark := decimal.NewFromInt(3500)
	rate := decimal.NewFromFloat(0.0001) // 0.01%

	fee, dir := calc.CalculateFundingFee(pos, mark, rate)
	// fee = 2 * 3500 * 0.0001 = 0.70
	expected := decimal.NewFromFloat(0.7)
	if !fee.Equal(expected) {
		t.Errorf("fee = %s, want %s", fee.StringFixed(4), expected.StringFixed(4))
	}
	if dir != domain.FundDirectionDebit {
		t.Errorf("long + positive rate should be debit, got %s", dir)
	}
}

func TestFundingFee_ShortReceivesOnPositiveRate(t *testing.T) {
	pos := shortPos(65000, 2, 10)
	mark := decimal.NewFromInt(3500)
	rate := decimal.NewFromFloat(0.0001)

	_, dir := calc.CalculateFundingFee(pos, mark, rate)
	if dir != domain.FundDirectionCredit {
		t.Errorf("short + positive rate should be credit, got %s", dir)
	}
}

func TestFundingFee_LongReceivesOnNegativeRate(t *testing.T) {
	pos := longPos(65000, 1, 10)
	mark := decimal.NewFromInt(3500)
	rate := decimal.NewFromFloat(-0.0001)

	_, dir := calc.CalculateFundingFee(pos, mark, rate)
	if dir != domain.FundDirectionCredit {
		t.Errorf("long + negative rate should be credit, got %s", dir)
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// 7. Cross Margin vs Isolated
// ═══════════════════════════════════════════════════════════════════════════

func TestCrossMargin_UsesWalletBalance(t *testing.T) {
	pos := longPos(65000, 1, 10)
	pos.MarginType = domain.MarginTypeCross

	// With cross margin, wallet balance of 50,000 is used as margin.
	info := calc.CalculateMarginInfo(pos, decimal.NewFromInt(58700), riskBTC, decimal.NewFromInt(50000))
	// marginBalance = 50000 + (58700-65000)*1 = 50000 - 6300 = 43700
	// mm = 58700 * 0.004 = 234.80
	// marginRatio = 234.80 / 43700 = 0.00537 → very safe
	if info.IsAtRisk {
		t.Error("cross margin with large wallet should not be at risk")
	}

	// Same position with isolated would be at risk.
	pos.MarginType = domain.MarginTypeIsolated
	info2 := calc.CalculateMarginInfo(pos, decimal.NewFromInt(58700), riskBTC, decimal.Zero)
	if !info2.IsLiquidatable {
		t.Error("isolated margin at 58700 should be liquidatable")
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// 8. Position Cache Thread Safety
// ═══════════════════════════════════════════════════════════════════════════

func TestPositionCache_ConcurrentReadWrite(t *testing.T) {
	c := cache.NewPositionCache()
	var wg sync.WaitGroup

	// Writer goroutines.
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			pos := domain.Position{
				ID:     uuid.New(),
				UserID: uuid.New(),
				Symbol: "BTCUSDT",
				Side:   domain.PositionSideLong,
			}
			c.UpdatePosition(pos)
		}(i)
	}

	// Reader goroutines.
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = c.GetAllPositionsForSymbol("BTCUSDT")
			_ = c.Size()
			c.UpdatePrice("BTCUSDT", decimal.NewFromInt(65000))
			_, _ = c.GetPrice("BTCUSDT")
		}()
	}

	wg.Wait()

	if c.Size() != 100 {
		t.Errorf("expected 100 positions, got %d", c.Size())
	}
}
