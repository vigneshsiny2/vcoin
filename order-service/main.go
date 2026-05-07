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

	"vcoins/order-service/di"
	"vcoins/order-service/domain"
	"vcoins/order-service/service"
)

func main() {
	// ── Environment configuration ───────────────────────────────────────

	dbDSN := envOrDefault("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/vcoins?sslmode=disable")
	redisAddr := envOrDefault("REDIS_ADDR", "localhost:6379")
	redisPass := envOrDefault("REDIS_PASSWORD", "")
	kafkaBrokers := envOrDefault("KAFKA_BROKERS", "localhost:9092")
	kafkaEnabled := envOrDefault("KAFKA_ENABLED", "false") == "true"
	ledgerURL := envOrDefault("LEDGER_SERVICE_URL", "http://localhost:8083")
	listenAddr := envOrDefault("LISTEN_ADDR", ":8082")

	// ── PostgreSQL ──────────────────────────────────────────────────────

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

	// ── Redis ───────────────────────────────────────────────────────────

	rdb := redis.NewClient(&redis.Options{Addr: redisAddr, Password: redisPass, DB: 0})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("redis ping: %v", err)
	}

	// ── External clients (stubs — replace with real HTTP clients) ──────

	ledgerClient := newHTTPLedgerClient(ledgerURL)
	priceFeed := newRedisPriceFeed(rdb)
	symbolInfo := newStaticSymbolInfoProvider()

	// ── Auth middleware placeholder ─────────────────────────────────────
	// In production this would validate JWTs from the user-service.
	authMw := func(c *gin.Context) {
		userID := c.GetHeader("X-User-ID")
		if userID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing X-User-ID"})
			return
		}
		c.Set("userID", userID)
		c.Next()
	}

	// ── Wire + start ────────────────────────────────────────────────────

	container, err := di.Wire(di.Config{
		DB:             db,
		Redis:          rdb,
		KafkaBrokers:   strings.Split(kafkaBrokers, ","),
		KafkaEnabled:   kafkaEnabled,
		Ledger:         ledgerClient,
		PriceFeed:      priceFeed,
		SymbolInfo:     symbolInfo,
		AuthMiddleware: authMw,
	})
	if err != nil {
		log.Fatalf("wire: %v", err)
	}

	router := container.SetupRouter(authMw)
	srv := &http.Server{
		Addr:         listenAddr,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// ── Background workers ──────────────────────────────────────────────

	bgCtx, bgCancel := context.WithCancel(context.Background())

	// Pending order processor — listens for price updates.
	go container.PendingProcessor.Start(bgCtx)

	// Order expiry worker — runs every hour.
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-bgCtx.Done():
				return
			case <-ticker.C:
				container.PendingProcessor.ExpireOldOrders(bgCtx)
			}
		}
	}()

	go func() {
		log.Printf("order-service listening on %s", listenAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	// ── Graceful shutdown ───────────────────────────────────────────────

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down order-service...")
	bgCancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("http shutdown: %v", err)
	}
	if err := container.Publisher.Close(); err != nil {
		log.Printf("publisher close: %v", err)
	}
	_ = rdb.Close()
	_ = sqlDB.Close()
	fmt.Println("order-service stopped cleanly")
}

func envOrDefault(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

// ═══════════════════════════════════════════════════════════════════════════
// Stub external clients (replace with real HTTP/gRPC clients in production)
// ═══════════════════════════════════════════════════════════════════════════

// httpLedgerClient is a placeholder for the ledger service HTTP client.
type httpLedgerClient struct{ baseURL string }

func newHTTPLedgerClient(url string) service.LedgerClient { return &httpLedgerClient{baseURL: url} }

func (c *httpLedgerClient) ProcessTradeFill(_ context.Context, req service.TradeFillRequest) (string, error) {
	// In production: POST {baseURL}/internal/transaction with TradeFill payload.
	// Returns the ledger transaction ID.
	return "ltx_" + req.ReferenceID, nil
}

func (c *httpLedgerClient) GetUserBalance(_ context.Context, userID, currency string) (decimal.Decimal, error) {
	// In production: GET {baseURL}/internal/balance/{userID}/{currency}
	return decimal.NewFromInt(100_000), nil
}

func (c *httpLedgerClient) GetUserFuturesMargin(_ context.Context, userID, currency string) (decimal.Decimal, error) {
	return decimal.NewFromInt(50_000), nil
}

// redisPriceFeed reads price ticks from Redis.
type redisPriceFeed struct{ rdb *redis.Client }

func newRedisPriceFeed(rdb *redis.Client) service.PriceFeedClient { return &redisPriceFeed{rdb: rdb} }

func (f *redisPriceFeed) GetTick(ctx context.Context, symbol string) (*domain.PriceTick, error) {
	// In production: HGETALL price:{symbol}
	// For now return a placeholder.
	return &domain.PriceTick{
		Symbol:    symbol,
		BidPrice:  decimal.NewFromInt(65000),
		AskPrice:  decimal.NewFromInt(65000),
		MidPrice:  decimal.NewFromInt(65000),
		Timestamp: time.Now().UTC(),
	}, nil
}

// staticSymbolInfoProvider returns hardcoded symbol info.
type staticSymbolInfoProvider struct{}

func newStaticSymbolInfoProvider() service.SymbolInfoProvider { return &staticSymbolInfoProvider{} }

func (p *staticSymbolInfoProvider) GetSymbolInfo(_ context.Context, symbol string) (*domain.SymbolInfo, error) {
	return &domain.SymbolInfo{
		Symbol:            symbol,
		BaseAsset:         symbol[:3],  // rough: BTC from BTCUSDT
		QuoteAsset:        "USDT",
		MinQty:            decimal.NewFromFloat(0.00001),
		MaxQty:            decimal.NewFromInt(1000),
		StepSize:          decimal.NewFromFloat(0.00001),
		TickSize:          decimal.NewFromFloat(0.01),
		MinNotional:       decimal.NewFromInt(10),
		MaxPriceDeviation: decimal.NewFromFloat(0.10),
		IsTrading:         true,
	}, nil
}

func (p *staticSymbolInfoProvider) GetRiskParameters(_ context.Context, symbol string) (*domain.RiskParameters, error) {
	return &domain.RiskParameters{
		Symbol:                symbol,
		MaxLeverage:           125,
		MaxPositionSizeUSDT:   decimal.NewFromInt(10_000_000),
		MaintenanceMarginRate: decimal.NewFromFloat(0.005),
	}, nil
}
