package di

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"vcoins/order-service/events"
	"vcoins/order-service/handler"
	"vcoins/order-service/internal/fees"
	"vcoins/order-service/repository"
	"vcoins/order-service/service"
)

// Container holds all wired dependencies.
type Container struct {
	DB               *gorm.DB
	Redis            *redis.Client
	Publisher        events.OrderEventPublisher
	OrderHandler     *handler.OrderHandler
	PendingProcessor *service.PendingOrderProcessor
	OrderExecutor    *service.OrderExecutor
}

type Config struct {
	DB           *gorm.DB
	Redis        *redis.Client
	KafkaBrokers []string
	KafkaEnabled bool
	Ledger       service.LedgerClient
	PriceFeed    service.PriceFeedClient
	SymbolInfo   service.SymbolInfoProvider
	AuthMiddleware gin.HandlerFunc // injected from user-service JWT validation
}

// Wire builds the full dependency graph.
func Wire(cfg Config) (*Container, error) {
	if cfg.DB == nil {
		return nil, fmt.Errorf("db connection is required")
	}
	if cfg.Redis == nil {
		return nil, fmt.Errorf("redis client is required")
	}

	// 1. Repositories.
	orderRepo := repository.NewOrderRepository(cfg.DB)
	positionRepo := repository.NewPositionRepository(cfg.DB)

	// 2. Event publisher.
	var pub events.OrderEventPublisher
	if cfg.KafkaEnabled && len(cfg.KafkaBrokers) > 0 {
		pub = events.NewKafkaOrderPublisher(cfg.KafkaBrokers)
	} else {
		pub = events.NewNoopOrderPublisher()
	}

	// 3. Services.
	feeCalc := fees.NewFeeCalculator()
	updatePub := service.NewOrderUpdatePublisher(cfg.Redis)
	positionSvc := service.NewPositionService(positionRepo, pub, updatePub)

	executor := service.NewOrderExecutor(
		orderRepo, positionRepo,
		cfg.Ledger, cfg.PriceFeed, cfg.SymbolInfo,
		feeCalc, pub, updatePub, positionSvc,
		cfg.Redis,
	)

	pendingProcessor := service.NewPendingOrderProcessor(orderRepo, executor, cfg.Redis)

	// 4. Handler.
	orderHandler := handler.NewOrderHandler(executor, orderRepo, positionSvc)

	return &Container{
		DB:               cfg.DB,
		Redis:            cfg.Redis,
		Publisher:        pub,
		OrderHandler:     orderHandler,
		PendingProcessor: pendingProcessor,
		OrderExecutor:    executor,
	}, nil
}

// SetupRouter creates the Gin engine and registers all routes.
func (c *Container) SetupRouter(authMw gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"status": "ok", "service": "order-service"})
	})

	c.OrderHandler.RegisterRoutes(r, authMw)

	return r
}
