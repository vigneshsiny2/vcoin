package di

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"vcoins/ledger-service/events"
	"vcoins/ledger-service/handler"
	"vcoins/ledger-service/internal/idempotency"
	"vcoins/ledger-service/repository"
	"vcoins/ledger-service/usecase"
)

// Container holds all wired dependencies for the ledger service.
type Container struct {
	DB        *gorm.DB
	Redis     *redis.Client
	Publisher events.LedgerEventPublisher
	Handler   *handler.LedgerHandler
}

// Config carries values needed to wire the container.
type Config struct {
	DB           *gorm.DB
	Redis        *redis.Client
	KafkaBrokers []string
	ServiceToken string
	KafkaEnabled bool
}

// Wire builds the full dependency graph (manual DI, no framework).
func Wire(cfg Config) (*Container, error) {
	if cfg.DB == nil {
		return nil, fmt.Errorf("db connection is required")
	}
	if cfg.Redis == nil {
		return nil, fmt.Errorf("redis client is required")
	}

	// 1. Repository
	repo := repository.NewLedgerRepository(cfg.DB)

	// 2. Event publisher
	var pub events.LedgerEventPublisher
	if cfg.KafkaEnabled && len(cfg.KafkaBrokers) > 0 {
		pub = events.NewKafkaPublisher(cfg.KafkaBrokers)
	} else {
		pub = events.NewNoopPublisher()
	}

	// 3. Use cases
	ledgerUC := usecase.NewLedgerUseCase(repo, pub)
	balanceUC := usecase.NewBalanceUseCase(repo)

	// 4. Idempotency store
	idem := idempotency.NewStore(cfg.Redis)

	// 5. HTTP handler
	h := handler.NewLedgerHandler(ledgerUC, balanceUC, repo, idem)

	return &Container{
		DB:        cfg.DB,
		Redis:     cfg.Redis,
		Publisher: pub,
		Handler:   h,
	}, nil
}

// SetupRouter creates the Gin engine and registers all routes.
func (c *Container) SetupRouter(serviceToken string) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	// Health check (no auth required).
	r.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"status": "ok", "service": "ledger-service"})
	})

	// Register all ledger endpoints.
	c.Handler.RegisterRoutes(r, serviceToken)

	return r
}
