package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/trustlayer/trustlayeros/internal/api"
	"github.com/trustlayer/trustlayeros/internal/api/handlers"
	"github.com/trustlayer/trustlayeros/internal/auth"
	"github.com/trustlayer/trustlayeros/internal/config"
	"github.com/trustlayer/trustlayeros/internal/db"
	"github.com/trustlayer/trustlayeros/internal/engine/policy"
	"github.com/trustlayer/trustlayeros/internal/engine/risk"
	"github.com/trustlayer/trustlayeros/internal/engine/trust"
	"github.com/trustlayer/trustlayeros/internal/events"
	"github.com/trustlayer/trustlayeros/internal/reputation"
	"github.com/trustlayer/trustlayeros/internal/session"
	"github.com/trustlayer/trustlayeros/internal/webhook"
	"go.uber.org/zap"
)

func main() {
	// Logger
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// Config
	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("loading config", zap.Error(err))
	}
	logger.Info("config loaded", zap.String("env", cfg.Environment), zap.String("port", cfg.Port))

	// Database
	ctx := context.Background()
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Fatal("connecting to database", zap.Error(err))
	}
	defer pool.Close()
	logger.Info("database connected")

	// Redis
	rdb, err := connectRedis(cfg.RedisURL)
	if err != nil {
		logger.Fatal("connecting to redis", zap.Error(err))
	}
	defer rdb.Close()
	logger.Info("redis connected")

	// Services
	apiKeySvc := auth.NewAPIKeyService(pool)
	jwtSvc := auth.NewJWTService(cfg.JWTSecret)
	sessionSvc := session.NewService(pool)
	eventsSvc := events.NewService(pool, rdb, logger)
	trustScorer := trust.NewScorer()
	riskScorer := risk.NewScorer()
	policyEngine := policy.NewEngine(pool)
	reputationSvc := reputation.NewService(pool)
	webhookSvc := webhook.NewService(pool, logger)

	// Handlers
	sessionHandler := handlers.NewSessionHandler(
		sessionSvc, eventsSvc, trustScorer, riskScorer,
		policyEngine, reputationSvc, webhookSvc,
	)
	eventHandler := handlers.NewEventHandler(eventsSvc)
	trustHandler := handlers.NewTrustHandler(
		sessionSvc, eventsSvc, trustScorer, riskScorer,
		policyEngine, reputationSvc,
	)
	webhookHandler := handlers.NewWebhookHandler(webhookSvc)
	policyHandler := handlers.NewPolicyHandler(pool)
	authHandler := handlers.NewAuthHandler(apiKeySvc, jwtSvc, pool)

	// Router
	router := api.SetupRouter(api.RouterDeps{
		SessionHandler: sessionHandler,
		EventHandler:   eventHandler,
		TrustHandler:   trustHandler,
		WebhookHandler: webhookHandler,
		PolicyHandler:  policyHandler,
		AuthHandler:    authHandler,
		APIKeySvc:      apiKeySvc,
		JWTSvc:         jwtSvc,
		Redis:          rdb,
		Logger:         logger,
		RateLimit:      cfg.RateLimitRequests,
	})

	// HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		logger.Info("server starting", zap.String("addr", server.Addr))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	<-quit
	logger.Info("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Fatal("forced shutdown", zap.Error(err))
	}
	logger.Info("server exited")
}

func connectRedis(redisURL string) (*redis.Client, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("parsing redis URL: %w", err)
	}

	rdb := redis.NewClient(opts)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("pinging redis: %w", err)
	}
	return rdb, nil
}
