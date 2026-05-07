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

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"vcoins/ledger-service/di"
)

func main() {
	// ── Load configuration from environment ─────────────────────────────

	dbDSN := envOrDefault("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/vcoins?sslmode=disable")
	redisAddr := envOrDefault("REDIS_ADDR", "localhost:6379")
	redisPass := envOrDefault("REDIS_PASSWORD", "")
	kafkaBrokers := envOrDefault("KAFKA_BROKERS", "localhost:9092")
	kafkaEnabled := envOrDefault("KAFKA_ENABLED", "false") == "true"
	serviceToken := envOrDefault("SERVICE_TOKEN", "dev-internal-token")
	listenAddr := envOrDefault("LISTEN_ADDR", ":8083")

	// ── PostgreSQL (GORM + pgx) ─────────────────────────────────────────

	db, err := gorm.Open(postgres.Open(dbDSN), &gorm.Config{
		Logger:                 logger.Default.LogMode(logger.Warn),
		SkipDefaultTransaction: true,
		PrepareStmt:            true,
	})
	if err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("failed to get sql.DB: %v", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	// ── Redis ───────────────────────────────────────────────────────────

	rdb := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPass,
		DB:       0,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}

	// ── Wire dependencies ───────────────────────────────────────────────

	container, err := di.Wire(di.Config{
		DB:           db,
		Redis:        rdb,
		KafkaBrokers: strings.Split(kafkaBrokers, ","),
		ServiceToken: serviceToken,
		KafkaEnabled: kafkaEnabled,
	})
	if err != nil {
		log.Fatalf("failed to wire dependencies: %v", err)
	}

	// ── HTTP server ─────────────────────────────────────────────────────

	router := container.SetupRouter(serviceToken)
	srv := &http.Server{
		Addr:         listenAddr,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine.
	go func() {
		log.Printf("ledger-service listening on %s", listenAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen error: %v", err)
		}
	}()

	// ── Graceful shutdown ───────────────────────────────────────────────

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down ledger-service...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("http server shutdown error: %v", err)
	}

	// Close Kafka publisher.
	if err := container.Publisher.Close(); err != nil {
		log.Printf("kafka publisher close error: %v", err)
	}

	// Close Redis.
	if err := rdb.Close(); err != nil {
		log.Printf("redis close error: %v", err)
	}

	// Close DB pool.
	if err := sqlDB.Close(); err != nil {
		log.Printf("db close error: %v", err)
	}

	fmt.Println("ledger-service stopped cleanly")
}

func envOrDefault(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
