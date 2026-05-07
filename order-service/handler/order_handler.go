package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"vcoins/order-service/domain"
	"vcoins/order-service/repository"
	"vcoins/order-service/service"
)

const ctxKeyUserID = "userID"

// OrderHandler exposes order and position HTTP endpoints.
type OrderHandler struct {
	executor    *service.OrderExecutor
	orderRepo   repository.OrderRepository
	positionSvc *service.PositionService
}

func NewOrderHandler(
	executor *service.OrderExecutor,
	orderRepo repository.OrderRepository,
	positionSvc *service.PositionService,
) *OrderHandler {
	return &OrderHandler{executor: executor, orderRepo: orderRepo, positionSvc: positionSvc}
}

// RegisterRoutes binds all order endpoints. authMw must set "userID" in context.
func (h *OrderHandler) RegisterRoutes(r *gin.Engine, authMw gin.HandlerFunc) {
	orders := r.Group("/orders", authMw)
	{
		orders.POST("", h.PlaceOrder)
		orders.DELETE("/:id", h.CancelOrder)
		orders.GET("/:id", h.GetOrder)
		orders.GET("", h.ListOrders)
		orders.GET("/:id/fills", h.GetOrderFills)
	}

	positions := r.Group("/positions", authMw)
	{
		positions.GET("", h.ListPositions)
		positions.GET("/:symbol", h.GetPosition)
		positions.POST("/:symbol/close", h.ClosePosition)
	}

	r.GET("/trades", authMw, h.ListTrades)
}

// ───────────────────────────────────────────────────────────────────────────
// POST /orders
// ───────────────────────────────────────────────────────────────────────────

func (h *OrderHandler) PlaceOrder(c *gin.Context) {
	var req domain.PlaceOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondErr(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	userID := getUserID(c)
	order := &domain.Order{
		ID:            uuid.New(),
		UserID:        userID,
		Symbol:        req.Symbol,
		MarketType:    req.MarketType,
		OrderType:     req.OrderType,
		Side:          req.Side,
		Quantity:      req.Quantity,
		Price:         req.Price,
		StopPrice:     req.StopPrice,
		Status:        domain.OrderStatusPending,
		ClientOrderID: req.ClientOrderID,
		Leverage:      req.Leverage,
		MarginType:    req.MarginType,
	}
	if order.Leverage < 1 {
		order.Leverage = 1
	}

	fill, err := h.executor.ExecuteOrder(c.Request.Context(), order)
	if err != nil {
		handleOrderError(c, err)
		return
	}

	resp := gin.H{"order": order}
	if fill != nil {
		resp["fill"] = fill
	}
	c.JSON(http.StatusCreated, gin.H{"data": resp, "timestamp": time.Now().UnixMilli()})
}

// ───────────────────────────────────────────────────────────────────────────
// DELETE /orders/:id
// ───────────────────────────────────────────────────────────────────────────

func (h *OrderHandler) CancelOrder(c *gin.Context) {
	orderID := c.Param("id")
	userID := getUserID(c)

	err := h.executor.CancelOrder(c.Request.Context(), orderID, userID.String())
	if err != nil {
		handleOrderError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "order cancelled"}, "timestamp": time.Now().UnixMilli()})
}

// ───────────────────────────────────────────────────────────────────────────
// GET /orders/:id
// ───────────────────────────────────────────────────────────────────────────

func (h *OrderHandler) GetOrder(c *gin.Context) {
	orderID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respondErr(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid order ID")
		return
	}

	order, err := h.orderRepo.GetOrderByID(c.Request.Context(), orderID)
	if err != nil {
		respondErr(c, http.StatusNotFound, domain.ErrCodeOrderNotFound, "order not found")
		return
	}

	// Verify ownership.
	if order.UserID != getUserID(c) {
		respondErr(c, http.StatusNotFound, domain.ErrCodeOrderNotFound, "order not found")
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": order, "timestamp": time.Now().UnixMilli()})
}

// ───────────────────────────────────────────────────────────────────────────
// GET /orders
// ───────────────────────────────────────────────────────────────────────────

func (h *OrderHandler) ListOrders(c *gin.Context) {
	var filters domain.OrderFilters
	_ = c.ShouldBindQuery(&filters)

	orders, err := h.orderRepo.GetUserOrders(c.Request.Context(), getUserID(c), filters)
	if err != nil {
		respondErr(c, http.StatusInternalServerError, domain.ErrCodeInternalError, "failed to list orders")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": orders, "timestamp": time.Now().UnixMilli()})
}

// ───────────────────────────────────────────────────────────────────────────
// GET /orders/:id/fills
// ───────────────────────────────────────────────────────────────────────────

func (h *OrderHandler) GetOrderFills(c *gin.Context) {
	orderID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respondErr(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid order ID")
		return
	}

	// Verify ownership.
	order, err := h.orderRepo.GetOrderByID(c.Request.Context(), orderID)
	if err != nil || order.UserID != getUserID(c) {
		respondErr(c, http.StatusNotFound, domain.ErrCodeOrderNotFound, "order not found")
		return
	}

	fills, err := h.orderRepo.GetOrderFills(c.Request.Context(), orderID)
	if err != nil {
		respondErr(c, http.StatusInternalServerError, domain.ErrCodeInternalError, "failed to get fills")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": fills, "timestamp": time.Now().UnixMilli()})
}

// ───────────────────────────────────────────────────────────────────────────
// GET /positions
// ───────────────────────────────────────────────────────────────────────────

func (h *OrderHandler) ListPositions(c *gin.Context) {
	positions, err := h.positionSvc.GetUserPositions(c.Request.Context(), getUserID(c).String())
	if err != nil {
		respondErr(c, http.StatusInternalServerError, domain.ErrCodeInternalError, "failed to list positions")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": positions, "timestamp": time.Now().UnixMilli()})
}

// ───────────────────────────────────────────────────────────────────────────
// GET /positions/:symbol
// ───────────────────────────────────────────────────────────────────────────

func (h *OrderHandler) GetPosition(c *gin.Context) {
	symbol := c.Param("symbol")
	pos, err := h.positionSvc.GetPosition(c.Request.Context(), getUserID(c).String(), symbol)
	if err != nil {
		respondErr(c, http.StatusNotFound, domain.ErrCodePositionNotFound, "position not found")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": pos, "timestamp": time.Now().UnixMilli()})
}

// ───────────────────────────────────────────────────────────────────────────
// POST /positions/:symbol/close
// ───────────────────────────────────────────────────────────────────────────

func (h *OrderHandler) ClosePosition(c *gin.Context) {
	symbol := c.Param("symbol")
	var req domain.ClosePositionRequest
	_ = c.ShouldBindJSON(&req)

	pos, err := h.positionSvc.GetPosition(c.Request.Context(), getUserID(c).String(), symbol)
	if err != nil || pos == nil {
		respondErr(c, http.StatusNotFound, domain.ErrCodePositionNotFound, "no open position for symbol")
		return
	}

	// Determine close quantity.
	closeQty := pos.Quantity
	if req.Quantity != nil && !req.Quantity.IsZero() {
		if req.Quantity.GreaterThan(pos.Quantity) {
			respondErr(c, http.StatusBadRequest, domain.ErrCodeInvalidQuantity, "quantity exceeds position size")
			return
		}
		closeQty = *req.Quantity
	}

	// Close by placing an opposite market order.
	closeSide := domain.SideSell
	if pos.Side == domain.PositionSideShort {
		closeSide = domain.SideBuy
	}

	marginType := pos.MarginType
	closeOrder := &domain.Order{
		ID:            uuid.New(),
		UserID:        pos.UserID,
		Symbol:        symbol,
		MarketType:    domain.MarketTypeFutures,
		OrderType:     domain.OrderTypeMarket,
		Side:          closeSide,
		Quantity:      closeQty,
		Status:        domain.OrderStatusPending,
		ClientOrderID: "close:" + pos.ID.String() + ":" + uuid.New().String()[:8],
		Leverage:      pos.Leverage,
		MarginType:    &marginType,
		FilledQuantity: decimal.Zero,
	}

	fill, err := h.executor.ExecuteOrder(c.Request.Context(), closeOrder)
	if err != nil {
		handleOrderError(c, err)
		return
	}

	resp := gin.H{"order": closeOrder}
	if fill != nil {
		resp["fill"] = fill
	}
	c.JSON(http.StatusOK, gin.H{"data": resp, "timestamp": time.Now().UnixMilli()})
}

// ───────────────────────────────────────────────────────────────────────────
// GET /trades
// ───────────────────────────────────────────────────────────────────────────

func (h *OrderHandler) ListTrades(c *gin.Context) {
	var filters domain.OrderFilters
	_ = c.ShouldBindQuery(&filters)

	trades, err := h.orderRepo.GetUserTrades(c.Request.Context(), getUserID(c), filters)
	if err != nil {
		respondErr(c, http.StatusInternalServerError, domain.ErrCodeInternalError, "failed to list trades")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": trades, "timestamp": time.Now().UnixMilli()})
}

// ───────────────────────────────────────────────────────────────────────────
// Helpers
// ───────────────────────────────────────────────────────────────────────────

func getUserID(c *gin.Context) uuid.UUID {
	v, _ := c.Get(ctxKeyUserID)
	s, _ := v.(string)
	id, _ := uuid.Parse(s)
	return id
}

func handleOrderError(c *gin.Context, err error) {
	var oe *domain.OrderError
	if errors.As(err, &oe) {
		status := http.StatusBadRequest
		switch oe.Code {
		case domain.ErrCodeOrderNotFound, domain.ErrCodePositionNotFound:
			status = http.StatusNotFound
		case domain.ErrCodeInsufficientBalance, domain.ErrCodeInsufficientMargin:
			status = http.StatusUnprocessableEntity
		case domain.ErrCodeDuplicateClientID:
			status = http.StatusConflict
		case domain.ErrCodeLedgerFailed, domain.ErrCodeBalanceLockFailed:
			status = http.StatusServiceUnavailable
		case domain.ErrCodeStalePriceData:
			status = http.StatusServiceUnavailable
		}
		respondErr(c, status, oe.Code, oe.Message)
		return
	}
	respondErr(c, http.StatusInternalServerError, domain.ErrCodeInternalError, "an internal error occurred")
}

func respondErr(c *gin.Context, status int, code, msg string) {
	c.JSON(status, gin.H{"error": domain.OrderError{Code: code, Message: msg}})
}
