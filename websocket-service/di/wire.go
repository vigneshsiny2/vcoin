package di

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
	redisclient "github.com/redis/go-redis/v9"

	"vcoins/websocket-service/handler"
	"vcoins/websocket-service/hub"
	redissub "vcoins/websocket-service/redis"
)

const defaultMaxConns = 100_000

type Container struct {
	Hub             *hub.ConnectionManager
	RedisSubscriber *redissub.RedisSubscriber
	WSHandler       *handler.WebSocketHandler
	HealthHandler   *handler.HealthHandler
}

type Config struct {
	Redis   *redisclient.Client
	JWTKey  []byte
}

func Wire(cfg Config) (*Container, error) {
	if cfg.Redis == nil {
		return nil, fmt.Errorf("redis client is required")
	}

	// Hub.
	connMgr := hub.NewConnectionManager(defaultMaxConns)

	// Snapshot fetcher.
	sf := redissub.NewSnapshotFetcher(cfg.Redis)

	// Auth + subscription handlers.
	authHandler := hub.NewAuthHandler(connMgr, cfg.Redis, cfg.JWTKey)
	subHandler := hub.NewSubscriptionHandler(connMgr, sf)

	// Redis subscriber.
	redisSub := redissub.NewRedisSubscriber(cfg.Redis, connMgr)

	// HTTP handlers.
	wsHandler := handler.NewWebSocketHandler(connMgr, authHandler, subHandler)
	healthHandler := handler.NewHealthHandler(connMgr, func() bool {
		return cfg.Redis.Ping(context.Background()).Err() == nil
	})

	return &Container{
		Hub: connMgr, RedisSubscriber: redisSub,
		WSHandler: wsHandler, HealthHandler: healthHandler,
	}, nil
}

func (c *Container) SetupRouter() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	handler.RegisterRoutes(r, c.WSHandler, c.HealthHandler)
	return r
}
