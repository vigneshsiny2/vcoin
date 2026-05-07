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

	"vcoins/user-service/di"
	authjwt "vcoins/user-service/internal/jwt"
)

func main() {
	// ── Environment configuration ───────────────────────────────────────

	dbDSN := envOrDefault("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/vcoins?sslmode=disable")
	redisAddr := envOrDefault("REDIS_ADDR", "localhost:6379")
	redisPass := envOrDefault("REDIS_PASSWORD", "")
	kafkaBrokers := envOrDefault("KAFKA_BROKERS", "localhost:9092")
	kafkaEnabled := envOrDefault("KAFKA_ENABLED", "false") == "true"
	aesKey := envOrDefault("AES_ENCRYPTION_KEY", "")        // base64-encoded 32-byte key — REQUIRED in production
	rsaPrivatePath := envOrDefault("RSA_PRIVATE_KEY_PATH", "") // PEM file paths
	rsaPublicPath := envOrDefault("RSA_PUBLIC_KEY_PATH", "")
	listenAddr := envOrDefault("LISTEN_ADDR", ":8081")

	// ── RSA Keys ────────────────────────────────────────────────────────

	var jwtMgr *authjwt.Manager
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr, Password: redisPass, DB: 0})

	if rsaPrivatePath != "" && rsaPublicPath != "" {
		priv, pub, err := authjwt.LoadKeysFromFiles(rsaPrivatePath, rsaPublicPath)
		if err != nil {
			log.Fatalf("load RSA keys: %v", err)
		}
		jwtMgr = authjwt.NewManager(priv, pub, rdb)
		log.Println("loaded RSA keys from files")
	} else {
		log.Println("WARNING: generating ephemeral RSA key pair — not for production")
		priv, pub, err := authjwt.GenerateKeyPair()
		if err != nil {
			log.Fatalf("generate RSA key pair: %v", err)
		}
		jwtMgr = authjwt.NewManager(priv, pub, rdb)
	}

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

	// ── Redis ping ──────────────────────────────────────────────────────

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("redis ping: %v", err)
	}

	// ── Wire + start ────────────────────────────────────────────────────

	container, err := di.Wire(di.Config{
		DB:           db,
		Redis:        rdb,
		JWTManager:   jwtMgr,
		KafkaBrokers: strings.Split(kafkaBrokers, ","),
		KafkaEnabled: kafkaEnabled,
		AESKey:       aesKey,
	})
	if err != nil {
		log.Fatalf("wire: %v", err)
	}

	router := container.SetupRouter()
	srv := &http.Server{
		Addr:         listenAddr,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("user-service listening on %s", listenAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	// ── Graceful shutdown ───────────────────────────────────────────────

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down user-service...")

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
	fmt.Println("user-service stopped cleanly")
}

func envOrDefault(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
