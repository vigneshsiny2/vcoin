package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"vcoins/risk-engine/di"
	"vcoins/risk-engine/service"
)

func main() {
	dbDSN := envOrDefault("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/vcoins?sslmode=disable")
	redisAddr := envOrDefault("REDIS_ADDR", "localhost:6379")
	redisPass := envOrDefault("REDIS_PASSWORD", "")
	kafkaBrokers := envOrDefault("KAFKA_BROKERS", "localhost:9092")
	kafkaEnabled := envOrDefault("KAFKA_ENABLED", "false") == "true"
	listenAddr := envOrDefault("LISTEN_ADDR", ":8084")

	// PostgreSQL.
	db, err := gorm.Open(postgres.Open(dbDSN), &gorm.Config{
		Logger:                 logger.Default.LogMode(logger.Warn),
		SkipDefaultTransaction: true,
		PrepareStmt:            true,
	})
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	// Redis.
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr, Password: redisPass, DB: 0})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("redis ping: %v", err)
	}

	// Stub ledger client.
	ledgerClient := &stubLedgerClient{}

	// Auth middleware placeholder.
	authMw := func(c *gin.Context) {
		userID := c.GetHeader("X-User-ID")
		if userID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing X-User-ID"})
			return
		}
		c.Set("userID", userID)
		c.Next()
	}
	adminMw := func(c *gin.Context) {
		adminID := c.GetHeader("X-Admin-ID")
		if adminID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing X-Admin-ID"})
			return
		}
		c.Set("adminID", adminID)
		c.Next()
	}

	// Wire.
	container, err := di.Wire(di.Config{
		DB:           db,
		Redis:        rdb,
		KafkaBrokers: strings.Split(kafkaBrokers, ","),
		KafkaEnabled: kafkaEnabled,
		Ledger:       ledgerClient,
		AuthMw:       authMw,
		AdminMw:      adminMw,
	})
	if err != nil {
		log.Fatalf("wire: %v", err)
	}

	// Load positions into cache.
	if err := container.Cache.LoadFromDB(context.Background(), container.PositionMonitor); err != nil {
		log.Printf("load positions into cache: %v (continuing with empty cache)", err)
	}

	router := container.SetupRouter(authMw, adminMw)
	srv := &http.Server{
		Addr:         listenAddr,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Background workers.
	bgCtx, bgCancel := context.WithCancel(context.Background())

	go container.PositionMonitor.Start(bgCtx)
	go container.LiquidationEngine.Start(bgCtx)
	go container.FundingFeeEngine.Start(bgCtx)

	go func() {
		log.Printf("risk-engine listening on %s", listenAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	// Graceful shutdown.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down risk-engine...")
	bgCancel()

	// Drain liquidation queue.
	container.LiquidationEngine.Drain()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("http shutdown: %v", err)
	}
	_ = container.Publisher.Close()
	_ = rdb.Close()
	_ = sqlDB.Close()
	fmt.Println("risk-engine stopped cleanly")
}

func envOrDefault(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

// Stub ledger client.
type stubLedgerClient struct{}

func (s *stubLedgerClient) ProcessLiquidation(_ context.Context, req service.LiquidationLedgerRequest) (string, error) {
	return "ltx_liq_" + req.ReferenceID, nil
}
func (s *stubLedgerClient) ProcessFundingFee(_ context.Context, req service.FundingFeeLedgerRequest) (string, error) {
	return "ltx_fee_" + req.ReferenceID, nil
}
func (s *stubLedgerClient) GetUserFuturesBalance(_ context.Context, _ string) (decimal.Decimal, error) {
	return decimal.NewFromInt(50000), nil
}
