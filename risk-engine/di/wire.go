package di

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"vcoins/risk-engine/events"
	"vcoins/risk-engine/handler"
	"vcoins/risk-engine/internal/cache"
	"vcoins/risk-engine/internal/margin"
	"vcoins/risk-engine/repository"
	"vcoins/risk-engine/service"
)

type Container struct {
	DB               *gorm.DB
	Redis            *redis.Client
	Publisher        events.RiskEventPublisher
	PositionMonitor  *service.PositionMonitor
	LiquidationEngine *service.LiquidationEngine
	FundingFeeEngine *service.FundingFeeEngine
	RiskHandler      *handler.RiskHandler
	AdminRiskHandler *handler.AdminRiskHandler
	Cache            *cache.PositionCache
}

type Config struct {
	DB             *gorm.DB
	Redis          *redis.Client
	KafkaBrokers   []string
	KafkaEnabled   bool
	Ledger         service.LedgerClient
	AuthMw         gin.HandlerFunc
	AdminMw        gin.HandlerFunc
}

func Wire(cfg Config) (*Container, error) {
	if cfg.DB == nil || cfg.Redis == nil {
		return nil, fmt.Errorf("db and redis are required")
	}

	// Repos.
	riskRepo := repository.NewRiskRepository(cfg.DB)
	liqRepo := repository.NewLiquidationRepository(cfg.DB)
	adlRepo := repository.NewADLRepository(cfg.DB)
	fundRepo := repository.NewInsuranceFundRepository(cfg.DB)
	fundingRepo := repository.NewFundingFeeRepository(cfg.DB)
	posRepo := repository.NewPositionRepository(cfg.DB)

	// Event publisher.
	var pub events.RiskEventPublisher
	if cfg.KafkaEnabled && len(cfg.KafkaBrokers) > 0 {
		pub = events.NewKafkaRiskPublisher(cfg.KafkaBrokers)
	} else {
		pub = events.NewNoopRiskPublisher()
	}

	// Internals.
	posCache := cache.NewPositionCache()
	calc := margin.NewCalculator()

	// Services.
	riskParamSvc := service.NewRiskParamService(riskRepo, cfg.Redis)
	insuranceSvc := service.NewInsuranceFundService(fundRepo, cfg.Redis)
	adlSvc := service.NewADLService(posCache, calc, riskParamSvc, adlRepo, pub, cfg.Ledger)
	liqEngine := service.NewLiquidationEngine(posCache, calc, riskParamSvc, liqRepo, insuranceSvc, adlSvc, cfg.Ledger, pub, cfg.Redis)
	monitor := service.NewPositionMonitor(posCache, calc, riskParamSvc, liqEngine, pub, cfg.Ledger, cfg.Redis)
	fundingEngine := service.NewFundingFeeEngine(posCache, calc, fundingRepo, pub, cfg.Ledger, cfg.Redis)

	// Handlers.
	riskHandler := handler.NewRiskHandler(monitor, adlSvc, fundingEngine)
	adminHandler := handler.NewAdminRiskHandler(riskParamSvc, liqEngine, insuranceSvc, adlSvc, posRepo)

	return &Container{
		DB: cfg.DB, Redis: cfg.Redis, Publisher: pub,
		PositionMonitor: monitor, LiquidationEngine: liqEngine,
		FundingFeeEngine: fundingEngine,
		RiskHandler: riskHandler, AdminRiskHandler: adminHandler,
		Cache: posCache,
	}, nil
}

func (c *Container) SetupRouter(authMw, adminMw gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"status": "ok", "service": "risk-engine"})
	})

	c.RiskHandler.RegisterRoutes(r, authMw)
	c.AdminRiskHandler.RegisterRoutes(r, adminMw)

	return r
}
