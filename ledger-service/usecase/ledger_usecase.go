package usecase

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"vcoins/ledger-service/domain"
	"vcoins/ledger-service/events"
	"vcoins/ledger-service/repository"
)

// LedgerUseCase defines the business operations that create ledger transactions.
type LedgerUseCase interface {
	ProcessTradeFill(ctx context.Context, req TradeFillRequest) (*domain.LedgerTransaction, error)
	ProcessDeposit(ctx context.Context, req DepositRequest) (*domain.LedgerTransaction, error)
	ProcessWithdrawal(ctx context.Context, req WithdrawalRequest) (*domain.LedgerTransaction, error)
	ProcessLiquidation(ctx context.Context, req LiquidationRequest) (*domain.LedgerTransaction, error)
	ProcessFundingFee(ctx context.Context, req FundingFeeRequest) (*domain.LedgerTransaction, error)
	AdminAdjustment(ctx context.Context, req AdminAdjustmentRequest) (*domain.LedgerTransaction, error)
}

// ───────────────────────────────────────────────────────────────────────────
// Request DTOs
// ───────────────────────────────────────────────────────────────────────────

type TradeFillRequest struct {
	UserID      uuid.UUID       `json:"user_id"      binding:"required"`
	Symbol      string          `json:"symbol"        binding:"required"`  // e.g. "BTCUSDT"
	Side        string          `json:"side"          binding:"required"`  // "buy" or "sell"
	Quantity    decimal.Decimal `json:"quantity"      binding:"required"`
	Price       decimal.Decimal `json:"price"         binding:"required"`
	Fee         decimal.Decimal `json:"fee"           binding:"required"`
	FeeAsset    string          `json:"fee_asset"     binding:"required"`  // e.g. "USDT"
	ReferenceID string          `json:"reference_id"  binding:"required"`
}

type DepositRequest struct {
	UserID      uuid.UUID       `json:"user_id"      binding:"required"`
	Currency    string          `json:"currency"      binding:"required"`
	Amount      decimal.Decimal `json:"amount"        binding:"required"`
	ReferenceID string          `json:"reference_id"  binding:"required"`
}

type WithdrawalRequest struct {
	UserID      uuid.UUID       `json:"user_id"      binding:"required"`
	Currency    string          `json:"currency"      binding:"required"`
	Amount      decimal.Decimal `json:"amount"        binding:"required"`
	Fee         decimal.Decimal `json:"fee"           binding:"required"`
	ReferenceID string          `json:"reference_id"  binding:"required"`
}

type LiquidationRequest struct {
	UserID              uuid.UUID       `json:"user_id"              binding:"required"`
	PositionID          uuid.UUID       `json:"position_id"          binding:"required"`
	Currency            string          `json:"currency"             binding:"required"`
	LossAmount          decimal.Decimal `json:"loss_amount"          binding:"required"`
	InsuranceFeeAmount  decimal.Decimal `json:"insurance_fee_amount" binding:"required"`
	ReferenceID         string          `json:"reference_id"         binding:"required"`
}

type FundingFeeRequest struct {
	UserID      uuid.UUID              `json:"user_id"      binding:"required"`
	PositionID  uuid.UUID              `json:"position_id"  binding:"required"`
	Currency    string                 `json:"currency"     binding:"required"`
	Amount      decimal.Decimal        `json:"amount"       binding:"required"`
	Direction   domain.FundingDirection `json:"direction"    binding:"required"` // "pay" or "receive"
	ReferenceID string                 `json:"reference_id" binding:"required"`
}

type AdminAdjustmentRequest struct {
	AdminID     uuid.UUID        `json:"admin_id"     binding:"required"`
	UserID      uuid.UUID        `json:"user_id"      binding:"required"`
	Currency    string           `json:"currency"     binding:"required"`
	Amount      decimal.Decimal  `json:"amount"       binding:"required"`
	Direction   domain.Direction `json:"direction"    binding:"required"` // "debit" or "credit"
	Reason      string           `json:"reason"       binding:"required"`
	ReferenceID string           `json:"reference_id" binding:"required"`
}

// ───────────────────────────────────────────────────────────────────────────
// Implementation
// ───────────────────────────────────────────────────────────────────────────

type ledgerUseCaseImpl struct {
	repo      repository.LedgerRepository
	publisher events.LedgerEventPublisher
}

func NewLedgerUseCase(repo repository.LedgerRepository, pub events.LedgerEventPublisher) LedgerUseCase {
	return &ledgerUseCaseImpl{repo: repo, publisher: pub}
}

// ───────────────────────────────────────────────────────────────────────────
// ProcessTradeFill
//
// BUY 0.1 BTC @ 65,000 USDT (fee 0.1% = 6.5 USDT):
//   Debit  user_spot       USDT  6,500.00   (user pays quote)
//   Credit user_spot       BTC       0.10   (user receives base)
//   Credit house_spot      USDT  6,500.00   (house receives quote)
//   Debit  house_spot      BTC       0.10   (house gives base)
//   Debit  user_spot       USDT      6.50   (fee taken from user)
//   Credit fee_revenue     USDT      6.50   (fee goes to revenue)
//
// SELL 0.1 BTC @ 65,000 USDT (fee 0.1% = 6.5 USDT):
//   Debit  user_spot       BTC       0.10   (user gives base)
//   Credit user_spot       USDT  6,500.00   (user receives quote)
//   Credit house_spot      BTC       0.10   (house receives base)
//   Debit  house_spot      USDT  6,500.00   (house pays quote)
//   Debit  user_spot       USDT      6.50   (fee taken from user)
//   Credit fee_revenue     USDT      6.50   (fee goes to revenue)
// ───────────────────────────────────────────────────────────────────────────

func (uc *ledgerUseCaseImpl) ProcessTradeFill(ctx context.Context, req TradeFillRequest) (*domain.LedgerTransaction, error) {
	// Parse symbol into base/quote. Convention: base = first part, quote = rest
	// For simplicity, the quote asset is always the last 4 chars (USDT, BUSD)
	// or 3 chars (BTC, ETH). We use the fee_asset as the quote for robustness.
	quoteAsset := req.FeeAsset
	baseAsset := req.Symbol[:len(req.Symbol)-len(quoteAsset)]
	if baseAsset == "" {
		return nil, fmt.Errorf("cannot parse base asset from symbol %s with fee_asset %s", req.Symbol, req.FeeAsset)
	}

	quoteAmount := req.Quantity.Mul(req.Price) // total quote cost

	// Resolve all six accounts.
	userSpotBase, err := uc.repo.GetOrCreateAccount(ctx, &req.UserID, domain.AccountTypeUserSpot, baseAsset)
	if err != nil {
		return nil, fmt.Errorf("user spot base account: %w", err)
	}
	userSpotQuote, err := uc.repo.GetOrCreateAccount(ctx, &req.UserID, domain.AccountTypeUserSpot, quoteAsset)
	if err != nil {
		return nil, fmt.Errorf("user spot quote account: %w", err)
	}
	houseSpotBase, err := uc.repo.GetOrCreateAccount(ctx, nil, domain.AccountTypeHouseSpot, baseAsset)
	if err != nil {
		return nil, fmt.Errorf("house spot base account: %w", err)
	}
	houseSpotQuote, err := uc.repo.GetOrCreateAccount(ctx, nil, domain.AccountTypeHouseSpot, quoteAsset)
	if err != nil {
		return nil, fmt.Errorf("house spot quote account: %w", err)
	}
	feeRevenueAcct, err := uc.repo.GetOrCreateAccount(ctx, nil, domain.AccountTypeFeeRevenue, quoteAsset)
	if err != nil {
		return nil, fmt.Errorf("fee revenue account: %w", err)
	}

	var entries []domain.LedgerEntry

	switch req.Side {
	case "buy":
		entries = []domain.LedgerEntry{
			{AccountID: userSpotQuote.ID, Direction: domain.DirectionDebit, Amount: quoteAmount, Currency: quoteAsset},
			{AccountID: userSpotBase.ID, Direction: domain.DirectionCredit, Amount: req.Quantity, Currency: baseAsset},
			{AccountID: houseSpotQuote.ID, Direction: domain.DirectionCredit, Amount: quoteAmount, Currency: quoteAsset},
			{AccountID: houseSpotBase.ID, Direction: domain.DirectionDebit, Amount: req.Quantity, Currency: baseAsset},
			{AccountID: userSpotQuote.ID, Direction: domain.DirectionDebit, Amount: req.Fee, Currency: quoteAsset},
			{AccountID: feeRevenueAcct.ID, Direction: domain.DirectionCredit, Amount: req.Fee, Currency: quoteAsset},
		}
	case "sell":
		entries = []domain.LedgerEntry{
			{AccountID: userSpotBase.ID, Direction: domain.DirectionDebit, Amount: req.Quantity, Currency: baseAsset},
			{AccountID: userSpotQuote.ID, Direction: domain.DirectionCredit, Amount: quoteAmount, Currency: quoteAsset},
			{AccountID: houseSpotBase.ID, Direction: domain.DirectionCredit, Amount: req.Quantity, Currency: baseAsset},
			{AccountID: houseSpotQuote.ID, Direction: domain.DirectionDebit, Amount: quoteAmount, Currency: quoteAsset},
			{AccountID: userSpotQuote.ID, Direction: domain.DirectionDebit, Amount: req.Fee, Currency: quoteAsset},
			{AccountID: feeRevenueAcct.ID, Direction: domain.DirectionCredit, Amount: req.Fee, Currency: quoteAsset},
		}
	default:
		return nil, fmt.Errorf("invalid trade side: %s (must be 'buy' or 'sell')", req.Side)
	}

	tx := &domain.LedgerTransaction{
		ReferenceID:     req.ReferenceID,
		TransactionType: domain.TransactionTypeTradeFill,
		Description:     fmt.Sprintf("Trade fill: %s %s %s @ %s", req.Side, req.Quantity.StringFixed(8), req.Symbol, req.Price.StringFixed(2)),
		Metadata: map[string]interface{}{
			"user_id":  req.UserID.String(),
			"symbol":   req.Symbol,
			"side":     req.Side,
			"quantity": req.Quantity.StringFixed(8),
			"price":    req.Price.StringFixed(8),
			"fee":      req.Fee.StringFixed(8),
		},
		Entries: entries,
	}

	if err := uc.repo.CreateTransaction(ctx, tx); err != nil {
		return nil, fmt.Errorf("create trade fill transaction: %w", err)
	}

	uc.publishEvents(ctx, tx, req.UserID)
	return tx, nil
}

// ───────────────────────────────────────────────────────────────────────────
// ProcessDeposit
// ───────────────────────────────────────────────────────────────────────────

func (uc *ledgerUseCaseImpl) ProcessDeposit(ctx context.Context, req DepositRequest) (*domain.LedgerTransaction, error) {
	userSpot, err := uc.repo.GetOrCreateAccount(ctx, &req.UserID, domain.AccountTypeUserSpot, req.Currency)
	if err != nil {
		return nil, fmt.Errorf("user spot account: %w", err)
	}
	houseSpot, err := uc.repo.GetOrCreateAccount(ctx, nil, domain.AccountTypeHouseSpot, req.Currency)
	if err != nil {
		return nil, fmt.Errorf("house spot account: %w", err)
	}

	tx := &domain.LedgerTransaction{
		ReferenceID:     req.ReferenceID,
		TransactionType: domain.TransactionTypeDeposit,
		Description:     fmt.Sprintf("Deposit %s %s", req.Amount.StringFixed(8), req.Currency),
		Metadata: map[string]interface{}{
			"user_id":  req.UserID.String(),
			"currency": req.Currency,
			"amount":   req.Amount.StringFixed(8),
		},
		Entries: []domain.LedgerEntry{
			{AccountID: userSpot.ID, Direction: domain.DirectionCredit, Amount: req.Amount, Currency: req.Currency},
			{AccountID: houseSpot.ID, Direction: domain.DirectionDebit, Amount: req.Amount, Currency: req.Currency},
		},
	}

	if err := uc.repo.CreateTransaction(ctx, tx); err != nil {
		return nil, fmt.Errorf("create deposit transaction: %w", err)
	}

	uc.publishEvents(ctx, tx, req.UserID)
	return tx, nil
}

// ───────────────────────────────────────────────────────────────────────────
// ProcessWithdrawal
// ───────────────────────────────────────────────────────────────────────────

func (uc *ledgerUseCaseImpl) ProcessWithdrawal(ctx context.Context, req WithdrawalRequest) (*domain.LedgerTransaction, error) {
	totalDebit := req.Amount.Add(req.Fee)

	userSpot, err := uc.repo.GetOrCreateAccount(ctx, &req.UserID, domain.AccountTypeUserSpot, req.Currency)
	if err != nil {
		return nil, fmt.Errorf("user spot account: %w", err)
	}

	// Pre-check balance before attempting the transaction.
	bal, err := uc.repo.GetBalance(ctx, userSpot.ID, req.Currency)
	if err != nil {
		return nil, fmt.Errorf("check balance: %w", err)
	}
	if bal.LessThan(totalDebit) {
		return nil, fmt.Errorf("%w: available %s, need %s %s", repository.ErrInsufficientBalance, bal.StringFixed(8), totalDebit.StringFixed(8), req.Currency)
	}

	houseSpot, err := uc.repo.GetOrCreateAccount(ctx, nil, domain.AccountTypeHouseSpot, req.Currency)
	if err != nil {
		return nil, fmt.Errorf("house spot account: %w", err)
	}
	feeRevenue, err := uc.repo.GetOrCreateAccount(ctx, nil, domain.AccountTypeFeeRevenue, req.Currency)
	if err != nil {
		return nil, fmt.Errorf("fee revenue account: %w", err)
	}

	entries := []domain.LedgerEntry{
		{AccountID: userSpot.ID, Direction: domain.DirectionDebit, Amount: totalDebit, Currency: req.Currency},
		{AccountID: houseSpot.ID, Direction: domain.DirectionCredit, Amount: req.Amount, Currency: req.Currency},
		{AccountID: feeRevenue.ID, Direction: domain.DirectionCredit, Amount: req.Fee, Currency: req.Currency},
	}

	tx := &domain.LedgerTransaction{
		ReferenceID:     req.ReferenceID,
		TransactionType: domain.TransactionTypeWithdrawal,
		Description:     fmt.Sprintf("Withdrawal %s %s (fee %s)", req.Amount.StringFixed(8), req.Currency, req.Fee.StringFixed(8)),
		Metadata: map[string]interface{}{
			"user_id":  req.UserID.String(),
			"currency": req.Currency,
			"amount":   req.Amount.StringFixed(8),
			"fee":      req.Fee.StringFixed(8),
		},
		Entries: entries,
	}

	if err := uc.repo.CreateTransaction(ctx, tx); err != nil {
		return nil, fmt.Errorf("create withdrawal transaction: %w", err)
	}

	uc.publishEvents(ctx, tx, req.UserID)
	return tx, nil
}

// ───────────────────────────────────────────────────────────────────────────
// ProcessLiquidation
// ───────────────────────────────────────────────────────────────────────────

func (uc *ledgerUseCaseImpl) ProcessLiquidation(ctx context.Context, req LiquidationRequest) (*domain.LedgerTransaction, error) {
	userMargin, err := uc.repo.GetOrCreateAccount(ctx, &req.UserID, domain.AccountTypeUserFuturesMargin, req.Currency)
	if err != nil {
		return nil, fmt.Errorf("user futures margin: %w", err)
	}
	houseFutures, err := uc.repo.GetOrCreateAccount(ctx, nil, domain.AccountTypeHouseFutures, req.Currency)
	if err != nil {
		return nil, fmt.Errorf("house futures account: %w", err)
	}
	insuranceFund, err := uc.repo.GetOrCreateAccount(ctx, nil, domain.AccountTypeInsuranceFund, req.Currency)
	if err != nil {
		return nil, fmt.Errorf("insurance fund account: %w", err)
	}

	// Total credited to house = lossAmount. Part goes to insurance fund.
	housePortion := req.LossAmount.Sub(req.InsuranceFeeAmount)

	entries := []domain.LedgerEntry{
		// User loses their margin.
		{AccountID: userMargin.ID, Direction: domain.DirectionDebit, Amount: req.LossAmount, Currency: req.Currency},
		// House receives the main portion.
		{AccountID: houseFutures.ID, Direction: domain.DirectionCredit, Amount: housePortion, Currency: req.Currency},
		// Insurance fund receives its fee.
		{AccountID: insuranceFund.ID, Direction: domain.DirectionCredit, Amount: req.InsuranceFeeAmount, Currency: req.Currency},
	}

	tx := &domain.LedgerTransaction{
		ReferenceID:     req.ReferenceID,
		TransactionType: domain.TransactionTypeLiquidation,
		Description:     fmt.Sprintf("Liquidation of position %s, loss %s %s", req.PositionID, req.LossAmount.StringFixed(8), req.Currency),
		Metadata: map[string]interface{}{
			"user_id":        req.UserID.String(),
			"position_id":    req.PositionID.String(),
			"loss_amount":    req.LossAmount.StringFixed(8),
			"insurance_fee":  req.InsuranceFeeAmount.StringFixed(8),
		},
		Entries: entries,
	}

	if err := uc.repo.CreateTransaction(ctx, tx); err != nil {
		return nil, fmt.Errorf("create liquidation transaction: %w", err)
	}

	uc.publishEvents(ctx, tx, req.UserID)
	return tx, nil
}

// ───────────────────────────────────────────────────────────────────────────
// ProcessFundingFee
// ───────────────────────────────────────────────────────────────────────────

func (uc *ledgerUseCaseImpl) ProcessFundingFee(ctx context.Context, req FundingFeeRequest) (*domain.LedgerTransaction, error) {
	userMargin, err := uc.repo.GetOrCreateAccount(ctx, &req.UserID, domain.AccountTypeUserFuturesMargin, req.Currency)
	if err != nil {
		return nil, fmt.Errorf("user futures margin: %w", err)
	}
	houseFutures, err := uc.repo.GetOrCreateAccount(ctx, nil, domain.AccountTypeHouseFutures, req.Currency)
	if err != nil {
		return nil, fmt.Errorf("house futures account: %w", err)
	}

	var entries []domain.LedgerEntry

	switch req.Direction {
	case domain.FundingDirectionPay:
		// User pays funding fee to house.
		entries = []domain.LedgerEntry{
			{AccountID: userMargin.ID, Direction: domain.DirectionDebit, Amount: req.Amount, Currency: req.Currency},
			{AccountID: houseFutures.ID, Direction: domain.DirectionCredit, Amount: req.Amount, Currency: req.Currency},
		}
	case domain.FundingDirectionReceive:
		// User receives funding fee from house.
		entries = []domain.LedgerEntry{
			{AccountID: houseFutures.ID, Direction: domain.DirectionDebit, Amount: req.Amount, Currency: req.Currency},
			{AccountID: userMargin.ID, Direction: domain.DirectionCredit, Amount: req.Amount, Currency: req.Currency},
		}
	default:
		return nil, fmt.Errorf("invalid funding direction: %s", req.Direction)
	}

	tx := &domain.LedgerTransaction{
		ReferenceID:     req.ReferenceID,
		TransactionType: domain.TransactionTypeFundingFee,
		Description:     fmt.Sprintf("Funding fee %s %s %s for position %s", req.Direction, req.Amount.StringFixed(8), req.Currency, req.PositionID),
		Metadata: map[string]interface{}{
			"user_id":     req.UserID.String(),
			"position_id": req.PositionID.String(),
			"direction":   string(req.Direction),
			"amount":      req.Amount.StringFixed(8),
		},
		Entries: entries,
	}

	if err := uc.repo.CreateTransaction(ctx, tx); err != nil {
		return nil, fmt.Errorf("create funding fee transaction: %w", err)
	}

	uc.publishEvents(ctx, tx, req.UserID)
	return tx, nil
}

// ───────────────────────────────────────────────────────────────────────────
// AdminAdjustment
// ───────────────────────────────────────────────────────────────────────────

func (uc *ledgerUseCaseImpl) AdminAdjustment(ctx context.Context, req AdminAdjustmentRequest) (*domain.LedgerTransaction, error) {
	userSpot, err := uc.repo.GetOrCreateAccount(ctx, &req.UserID, domain.AccountTypeUserSpot, req.Currency)
	if err != nil {
		return nil, fmt.Errorf("user spot account: %w", err)
	}
	houseSpot, err := uc.repo.GetOrCreateAccount(ctx, nil, domain.AccountTypeHouseSpot, req.Currency)
	if err != nil {
		return nil, fmt.Errorf("house spot account: %w", err)
	}

	var entries []domain.LedgerEntry

	switch req.Direction {
	case domain.DirectionCredit:
		// Admin credits the user — house funds the adjustment.
		entries = []domain.LedgerEntry{
			{AccountID: houseSpot.ID, Direction: domain.DirectionDebit, Amount: req.Amount, Currency: req.Currency},
			{AccountID: userSpot.ID, Direction: domain.DirectionCredit, Amount: req.Amount, Currency: req.Currency},
		}
	case domain.DirectionDebit:
		// Admin debits the user — funds return to house.
		entries = []domain.LedgerEntry{
			{AccountID: userSpot.ID, Direction: domain.DirectionDebit, Amount: req.Amount, Currency: req.Currency},
			{AccountID: houseSpot.ID, Direction: domain.DirectionCredit, Amount: req.Amount, Currency: req.Currency},
		}
	default:
		return nil, fmt.Errorf("invalid admin adjustment direction: %s", req.Direction)
	}

	tx := &domain.LedgerTransaction{
		ReferenceID:     req.ReferenceID,
		TransactionType: domain.TransactionTypeAdminAdjustment,
		Description:     fmt.Sprintf("Admin adjustment by %s: %s %s %s — %s", req.AdminID, req.Direction, req.Amount.StringFixed(8), req.Currency, req.Reason),
		Metadata: map[string]interface{}{
			"admin_id":  req.AdminID.String(),
			"user_id":   req.UserID.String(),
			"currency":  req.Currency,
			"direction": string(req.Direction),
			"amount":    req.Amount.StringFixed(8),
			"reason":    req.Reason,
		},
		Entries: entries,
	}

	if err := uc.repo.CreateTransaction(ctx, tx); err != nil {
		return nil, fmt.Errorf("create admin adjustment transaction: %w", err)
	}

	uc.publishEvents(ctx, tx, req.UserID)
	return tx, nil
}

// ───────────────────────────────────────────────────────────────────────────
// Kafka event publishing helper
// ───────────────────────────────────────────────────────────────────────────

func (uc *ledgerUseCaseImpl) publishEvents(ctx context.Context, tx *domain.LedgerTransaction, userID uuid.UUID) {
	if uc.publisher == nil {
		return
	}

	// Collect unique affected account IDs.
	seen := make(map[string]struct{})
	var acctIDs []string
	for _, e := range tx.Entries {
		s := e.AccountID.String()
		if _, ok := seen[s]; !ok {
			seen[s] = struct{}{}
			acctIDs = append(acctIDs, s)
		}
	}

	// Fire-and-forget: event publishing failures must not roll back the ledger transaction.
	_ = uc.publisher.PublishTransactionCreated(ctx, events.LedgerTransactionCreated{
		TransactionID:    tx.ID.String(),
		ReferenceID:      tx.ReferenceID,
		TransactionType:  string(tx.TransactionType),
		AffectedAccounts: acctIDs,
		CreatedAt:        tx.CreatedAt,
	})

	// Publish per-user balance update hint (consumer will re-derive from ledger).
	_ = uc.publisher.PublishBalanceUpdated(ctx, events.BalanceUpdated{
		UserID:        userID.String(),
		TransactionID: tx.ID.String(),
	})
}
