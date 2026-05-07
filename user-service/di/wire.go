package di

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"vcoins/user-service/events"
	"vcoins/user-service/handler"
	authjwt "vcoins/user-service/internal/jwt"
	"vcoins/user-service/middleware"
	"vcoins/user-service/repository"
	"vcoins/user-service/usecase"
)

// Container holds all wired dependencies.
type Container struct {
	DB              *gorm.DB
	Redis           *redis.Client
	Publisher       events.AuthEventPublisher
	AuthHandler     *handler.AuthHandler
	AdminHandler    *handler.AdminAuthHandler
	JWTManager      *authjwt.Manager
}

type Config struct {
	DB           *gorm.DB
	Redis        *redis.Client
	JWTManager   *authjwt.Manager
	KafkaBrokers []string
	KafkaEnabled bool
	AESKey       string // base64 AES-256 encryption key
}

// Wire builds the full dependency graph.
func Wire(cfg Config) (*Container, error) {
	if cfg.DB == nil {
		return nil, fmt.Errorf("db connection is required")
	}
	if cfg.Redis == nil {
		return nil, fmt.Errorf("redis client is required")
	}
	if cfg.JWTManager == nil {
		return nil, fmt.Errorf("jwt manager is required")
	}

	// 1. Repositories.
	userRepo := repository.NewUserRepository(cfg.DB)
	sessionRepo := repository.NewSessionRepository(cfg.DB)
	adminRepo := repository.NewAdminRepository(cfg.DB)

	// 2. Event publisher.
	var pub events.AuthEventPublisher
	if cfg.KafkaEnabled && len(cfg.KafkaBrokers) > 0 {
		pub = events.NewKafkaAuthPublisher(cfg.KafkaBrokers)
	} else {
		pub = events.NewNoopAuthPublisher()
	}

	// 3. Use cases.
	authUC := usecase.NewAuthUseCase(userRepo, sessionRepo, cfg.JWTManager, pub, cfg.AESKey)
	sessionUC := usecase.NewSessionUseCase(sessionRepo)

	// 4. Handlers.
	authHandler := handler.NewAuthHandler(authUC, sessionUC)
	adminHandler := handler.NewAdminAuthHandler(adminRepo, cfg.JWTManager, cfg.AESKey)

	return &Container{
		DB:           cfg.DB,
		Redis:        cfg.Redis,
		Publisher:    pub,
		AuthHandler:  authHandler,
		AdminHandler: adminHandler,
		JWTManager:   cfg.JWTManager,
	}, nil
}

// SetupRouter creates the Gin engine and registers all routes.
func (c *Container) SetupRouter() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	// Health check.
	r.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"status": "ok", "service": "user-service"})
	})

	// Middleware instances.
	authMw := middleware.AuthRequired(c.JWTManager)
	deviceMw := middleware.DeviceRequired()

	// Rate limiters.
	registerRL := middleware.RateLimiter(c.Redis, middleware.RateLimitRegister)
	loginRL := middleware.RateLimiter(c.Redis, middleware.RateLimitLogin)
	refreshRL := middleware.RateLimiter(c.Redis, middleware.RateLimitRefresh)
	twoFARL := middleware.RateLimiter(c.Redis, middleware.RateLimit2FA)
	globalRL := middleware.RateLimiter(c.Redis, middleware.RateLimitGlobal)

	// Apply global rate limiter.
	r.Use(globalRL)

	// Register user auth routes.
	c.AuthHandler.RegisterRoutes(r, authMw, deviceMw, loginRL, registerRL, refreshRL, twoFARL)

	// Register admin auth routes.
	c.AdminHandler.RegisterRoutes(r, loginRL, twoFARL)

	return r
}
