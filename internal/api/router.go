package api

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/trustlayer/trustlayeros/internal/api/handlers"
	"github.com/trustlayer/trustlayeros/internal/api/middleware"
	"github.com/trustlayer/trustlayeros/internal/auth"
	"go.uber.org/zap"
)

// RouterDeps groups all handler dependencies.
type RouterDeps struct {
	SessionHandler *handlers.SessionHandler
	EventHandler   *handlers.EventHandler
	TrustHandler   *handlers.TrustHandler
	WebhookHandler *handlers.WebhookHandler
	PolicyHandler  *handlers.PolicyHandler
	AuthHandler    *handlers.AuthHandler
	APIKeySvc      *auth.APIKeyService
	JWTSvc         *auth.JWTService
	Redis          *redis.Client
	Logger         *zap.Logger
	RateLimit      int
}

// SetupRouter creates and configures the gin router.
func SetupRouter(deps RouterDeps) *gin.Engine {
	r := gin.New()

	// Global middleware
	r.Use(gin.Recovery())
	r.Use(middleware.Logger(deps.Logger))

	// Health check — no auth
	r.GET("/health", handlers.Health)
	r.GET("/", handlers.Health)

	// API v1 routes
	v1 := r.Group("/v1")
	{
		// Auth middleware for all v1 routes
		authMW := middleware.Auth(deps.APIKeySvc, deps.JWTSvc)
		rateMW := middleware.RateLimit(deps.Redis, deps.RateLimit, time.Minute)

		v1.Use(authMW, rateMW)

		// Auth — key management & token issuance (requires secret key)
		authRoutes := v1.Group("/auth")
		authRoutes.Use(middleware.RequireSecretKey())
		{
			authRoutes.POST("/keys", deps.AuthHandler.GenerateKeys)
			authRoutes.POST("/keys/rotate", deps.AuthHandler.RotateKeys)
			authRoutes.POST("/token", deps.AuthHandler.IssueToken)
		}

		// Sessions
		v1.POST("/sessions", deps.SessionHandler.CreateSession)
		v1.GET("/sessions/:id", deps.SessionHandler.GetSession)
		v1.POST("/sessions/:id/complete", deps.SessionHandler.CompleteSession)

		// Events
		v1.POST("/events", deps.EventHandler.IngestEvent)
		v1.POST("/events/batch", deps.EventHandler.IngestBatch)

		// Trust intelligence
		v1.GET("/trust/:session_id", deps.TrustHandler.GetTrustScore)
		v1.GET("/risk/:session_id", deps.TrustHandler.GetRiskScore)
		v1.POST("/evaluate", deps.TrustHandler.Evaluate)

		// Webhooks (server-side key required)
		webhooks := v1.Group("/webhooks")
		webhooks.Use(middleware.RequireSecretKey())
		{
			webhooks.POST("", deps.WebhookHandler.Register)
			webhooks.GET("", deps.WebhookHandler.List)
			webhooks.DELETE("/:id", deps.WebhookHandler.Delete)
		}

		// Policies (server-side key required)
		policies := v1.Group("/policies")
		policies.Use(middleware.RequireSecretKey())
		{
			policies.POST("", deps.PolicyHandler.Create)
			policies.GET("", deps.PolicyHandler.List)
			policies.PUT("/:id", deps.PolicyHandler.Update)
			policies.DELETE("/:id", deps.PolicyHandler.Delete)
		}
	}

	return r
}
