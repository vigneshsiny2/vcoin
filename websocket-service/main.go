package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	redisclient "github.com/redis/go-redis/v9"

	"vcoins/websocket-service/di"
	"vcoins/websocket-service/hub"
)

func main() {
	redisAddr := envOrDefault("REDIS_ADDR", "localhost:6379")
	redisPass := envOrDefault("REDIS_PASSWORD", "")
	listenAddr := envOrDefault("LISTEN_ADDR", ":8085")
	jwtKey := envOrDefault("JWT_SECRET", "dev-secret-key")

	// Redis.
	rdb := redisclient.NewClient(&redisclient.Options{
		Addr: redisAddr, Password: redisPass, DB: 0,
		PoolSize: 50, MinIdleConns: 10,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("redis ping: %v", err)
	}

	// Wire.
	container, err := di.Wire(di.Config{
		Redis:  rdb,
		JWTKey: []byte(jwtKey),
	})
	if err != nil {
		log.Fatalf("wire: %v", err)
	}

	router := container.SetupRouter()

	// Prometheus metrics endpoint — register on the same mux.
	metricsHandler := promhttp.Handler()
	router.GET("/metrics", func(c *gin.Context) {
		metricsHandler.ServeHTTP(c.Writer, c.Request)
	})

	srv := &http.Server{
		Addr:         listenAddr,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	bgCtx, bgCancel := context.WithCancel(context.Background())

	// Start hub event loop.
	go container.Hub.Run(bgCtx)

	// Start Redis subscriber.
	go container.RedisSubscriber.Start(bgCtx)

	// Start auth timeout checker.
	go hub.StartAuthTimeoutChecker(bgCtx, container.Hub)

	go func() {
		log.Printf("websocket-service listening on %s", listenAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	// Graceful shutdown.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down websocket-service...")
	bgCancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("http shutdown: %v", err)
	}
	_ = rdb.Close()
	fmt.Println("websocket-service stopped cleanly")
}

func envOrDefault(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
