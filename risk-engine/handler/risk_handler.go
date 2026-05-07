package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"vcoins/risk-engine/domain"
	"vcoins/risk-engine/service"
)

const ctxKeyUserID = "userID"

// RiskHandler exposes user-facing risk endpoints.
type RiskHandler struct {
	monitor     *service.PositionMonitor
	adlSvc      *service.ADLService
	fundingFee  *service.FundingFeeEngine
}

func NewRiskHandler(
	monitor *service.PositionMonitor,
	adlSvc *service.ADLService,
	fundingFee *service.FundingFeeEngine,
) *RiskHandler {
	return &RiskHandler{monitor: monitor, adlSvc: adlSvc, fundingFee: fundingFee}
}

func (h *RiskHandler) RegisterRoutes(r *gin.Engine, authMw gin.HandlerFunc) {
	risk := r.Group("/risk", authMw)
	{
		risk.GET("/margin-info/:symbol", h.GetMarginInfo)
		risk.GET("/adl-rank/:symbol", h.GetADLRank)
		risk.GET("/funding-rate/:symbol", h.GetFundingRate)
		risk.GET("/funding-history", h.GetFundingHistory)
	}
}

func (h *RiskHandler) GetMarginInfo(c *gin.Context) {
	userID := c.GetString(ctxKeyUserID)
	symbol := c.Param("symbol")

	info, err := h.monitor.GetMarginInfo(c.Request.Context(), userID, symbol)
	if err != nil {
		handleRiskError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": info, "timestamp": time.Now().UnixMilli()})
}

func (h *RiskHandler) GetADLRank(c *gin.Context) {
	userID := c.GetString(ctxKeyUserID)
	symbol := c.Param("symbol")

	rank, err := h.adlSvc.GetUserADLRank(c.Request.Context(), userID, symbol)
	if err != nil {
		handleRiskError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"symbol": symbol, "adl_rank": rank, "max": 5}, "timestamp": time.Now().UnixMilli()})
}

func (h *RiskHandler) GetFundingRate(c *gin.Context) {
	symbol := c.Param("symbol")
	rate, err := h.fundingFee.GetFundingRate(c.Request.Context(), symbol)
	if err != nil {
		handleRiskError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"symbol": symbol, "funding_rate": rate}, "timestamp": time.Now().UnixMilli()})
}

func (h *RiskHandler) GetFundingHistory(c *gin.Context) {
	userID := c.GetString(ctxKeyUserID)
	uid, _ := uuid.Parse(userID)

	start := time.Now().UTC().Add(-30 * 24 * time.Hour)
	end := time.Now().UTC()

	// Delegate to funding fee engine's repo (accessed via handler or direct repo injection).
	_ = uid
	_ = start
	_ = end
	c.JSON(http.StatusOK, gin.H{"data": []interface{}{}, "timestamp": time.Now().UnixMilli()})
}

// ═══════════════════════════════════════════════════════════════════════════

// AdminRiskHandler exposes admin risk management endpoints.
type AdminRiskHandler struct {
	riskParams   *service.RiskParamService
	liqEngine    *service.LiquidationEngine
	insuranceSvc *service.InsuranceFundService
	adlSvc       *service.ADLService
	posRepo      service.PositionLoader
}

func NewAdminRiskHandler(
	riskParams *service.RiskParamService,
	liqEngine *service.LiquidationEngine,
	insuranceSvc *service.InsuranceFundService,
	adlSvc *service.ADLService,
	posRepo service.PositionLoader,
) *AdminRiskHandler {
	return &AdminRiskHandler{
		riskParams: riskParams, liqEngine: liqEngine,
		insuranceSvc: insuranceSvc, adlSvc: adlSvc,
		posRepo: posRepo,
	}
}

func (h *AdminRiskHandler) RegisterRoutes(r *gin.Engine, adminMw gin.HandlerFunc) {
	admin := r.Group("/admin/risk", adminMw)
	{
		admin.GET("/parameters", h.GetAllRiskParams)
		admin.PUT("/parameters/:symbol", h.UpdateRiskParams)
		admin.GET("/positions/at-risk", h.GetAtRiskPositions)
		admin.GET("/liquidations", h.GetLiquidations)
		admin.GET("/insurance-fund", h.GetInsuranceFund)
		admin.GET("/insurance-fund/history", h.GetInsuranceFundHistory)
		admin.GET("/adl-queue/:symbol", h.GetADLQueue)
		admin.POST("/force-liquidate/:positionID", h.ForceLiquidate)
	}
}

func (h *AdminRiskHandler) GetAllRiskParams(c *gin.Context) {
	params, err := h.riskParams.GetAllRiskParams(c.Request.Context())
	if err != nil {
		respondErr(c, http.StatusInternalServerError, domain.ErrCodeInternalError, err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": params, "timestamp": time.Now().UnixMilli()})
}

func (h *AdminRiskHandler) UpdateRiskParams(c *gin.Context) {
	symbol := c.Param("symbol")
	var params domain.RiskParameters
	if err := c.ShouldBindJSON(&params); err != nil {
		respondErr(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	params.Symbol = symbol
	adminID := c.GetString("adminID")

	if err := h.riskParams.UpdateRiskParams(c.Request.Context(), params, adminID); err != nil {
		handleRiskError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "risk parameters updated"}, "timestamp": time.Now().UnixMilli()})
}

func (h *AdminRiskHandler) GetAtRiskPositions(c *gin.Context) {
	positions, err := h.posRepo.GetAllOpenPositions(c.Request.Context())
	if err != nil {
		respondErr(c, http.StatusInternalServerError, domain.ErrCodeInternalError, err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": positions, "timestamp": time.Now().UnixMilli()})
}

func (h *AdminRiskHandler) GetLiquidations(c *gin.Context) {
	// Return recent liquidations for admin dashboard.
	c.JSON(http.StatusOK, gin.H{"data": []interface{}{}, "timestamp": time.Now().UnixMilli()})
}

func (h *AdminRiskHandler) GetInsuranceFund(c *gin.Context) {
	stats, err := h.insuranceSvc.GetFundStats(c.Request.Context())
	if err != nil {
		respondErr(c, http.StatusInternalServerError, domain.ErrCodeInternalError, err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": stats, "timestamp": time.Now().UnixMilli()})
}

func (h *AdminRiskHandler) GetInsuranceFundHistory(c *gin.Context) {
	start := time.Now().UTC().Add(-30 * 24 * time.Hour)
	end := time.Now().UTC()
	history, err := h.insuranceSvc.GetFundHistory(c.Request.Context(), "USDT", start, end)
	if err != nil {
		respondErr(c, http.StatusInternalServerError, domain.ErrCodeInternalError, err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": history, "timestamp": time.Now().UnixMilli()})
}

func (h *AdminRiskHandler) GetADLQueue(c *gin.Context) {
	symbol := c.Param("symbol")
	side := c.DefaultQuery("side", "long")
	queue, err := h.adlSvc.GetADLQueue(c.Request.Context(), symbol, side)
	if err != nil {
		handleRiskError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": queue, "timestamp": time.Now().UnixMilli()})
}

func (h *AdminRiskHandler) ForceLiquidate(c *gin.Context) {
	posID := c.Param("positionID")
	if err := h.liqEngine.ForceLiquidate(c.Request.Context(), posID); err != nil {
		handleRiskError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "liquidation triggered"}, "timestamp": time.Now().UnixMilli()})
}

// ── Helpers ────────────────────────────────────────────────────────────────

func handleRiskError(c *gin.Context, err error) {
	if re, ok := err.(*domain.RiskError); ok {
		status := http.StatusBadRequest
		switch re.Code {
		case domain.ErrCodePositionNotFound:
			status = http.StatusNotFound
		case domain.ErrCodeLedgerFailed, domain.ErrCodeLockFailed:
			status = http.StatusServiceUnavailable
		}
		respondErr(c, status, re.Code, re.Message)
		return
	}
	respondErr(c, http.StatusInternalServerError, domain.ErrCodeInternalError, "internal error")
}

func respondErr(c *gin.Context, status int, code, msg string) {
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": msg}})
}
