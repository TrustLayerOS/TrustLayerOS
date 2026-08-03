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
	SessionHandler    *handlers.SessionHandler
	EventHandler      *handlers.EventHandler
	TrustHandler      *handlers.TrustHandler
	WebhookHandler    *handlers.WebhookHandler
	PolicyHandler     *handlers.PolicyHandler
	AuthHandler       *handlers.AuthHandler
	StreamHandler     *handlers.StreamHandler
	AlertHandler      *handlers.AlertHandler
	ComplianceHandler *handlers.ComplianceHandler
	APIKeySvc         *auth.APIKeyService
	JWTSvc            *auth.JWTService
	Redis             *redis.Client
	Logger            *zap.Logger
	RateLimit         int
}

// SetupRouter creates and configures the gin router.
func SetupRouter(deps RouterDeps) *gin.Engine {
	r := gin.New()

	r.Use(gin.Recovery())
	r.Use(middleware.Logger(deps.Logger))

	// Health — no auth
	r.GET("/health", handlers.Health)
	r.GET("/", handlers.Health)

	v1 := r.Group("/v1")
	{
		authMW := middleware.Auth(deps.APIKeySvc, deps.JWTSvc)
		rateMW := middleware.RateLimit(deps.Redis, deps.RateLimit, time.Minute)
		v1.Use(authMW, rateMW)

		// ── Auth ──────────────────────────────────────────────────────────
		authRoutes := v1.Group("/auth")
		authRoutes.Use(middleware.RequireSecretKey())
		{
			authRoutes.POST("/keys", deps.AuthHandler.GenerateKeys)
			authRoutes.POST("/keys/rotate", deps.AuthHandler.RotateKeys)
			authRoutes.POST("/token", deps.AuthHandler.IssueToken)
		}

		// ── Sessions ──────────────────────────────────────────────────────
		v1.GET("/sessions", deps.SessionHandler.ListSessions)
		v1.POST("/sessions", deps.SessionHandler.CreateSession)
		v1.GET("/sessions/:id", deps.SessionHandler.GetSession)
		v1.POST("/sessions/:id/complete", deps.SessionHandler.CompleteSession)
		v1.GET("/sessions/:id/stream", deps.StreamHandler.StreamSession) // SSE

		// ── Events ────────────────────────────────────────────────────────
		v1.POST("/events", deps.EventHandler.IngestEvent)
		v1.POST("/events/batch", deps.EventHandler.IngestBatch)

		// ── Trust Intelligence ────────────────────────────────────────────
		v1.GET("/trust/:session_id", deps.TrustHandler.GetTrustScore)
		v1.GET("/risk/:session_id", deps.TrustHandler.GetRiskScore)
		v1.POST("/evaluate", deps.TrustHandler.Evaluate)

		// ── Webhooks (secret key) ─────────────────────────────────────────
		webhooks := v1.Group("/webhooks")
		webhooks.Use(middleware.RequireSecretKey())
		{
			webhooks.POST("", deps.WebhookHandler.Register)
			webhooks.GET("", deps.WebhookHandler.List)
			webhooks.DELETE("/:id", deps.WebhookHandler.Delete)
			webhooks.GET("/:id/deliveries", deps.WebhookHandler.GetDeliveries)
		}

		// ── Policies (secret key) ─────────────────────────────────────────
		policies := v1.Group("/policies")
		policies.Use(middleware.RequireSecretKey())
		{
			policies.POST("", deps.PolicyHandler.Create)
			policies.GET("", deps.PolicyHandler.List)
			policies.PUT("/:id", deps.PolicyHandler.Update)
			policies.DELETE("/:id", deps.PolicyHandler.Delete)
		}

		// ── Alerts ────────────────────────────────────────────────────────
		alerts := v1.Group("/alerts")
		{
			alerts.GET("", deps.AlertHandler.List)
			alerts.POST("/:id/resolve", deps.AlertHandler.Resolve)
		}

		// ── Compliance (secret key) ───────────────────────────────────────
		compliance := v1.Group("/compliance")
		compliance.Use(middleware.RequireSecretKey())
		{
			compliance.POST("/consent", deps.ComplianceHandler.GrantConsent)
			compliance.DELETE("/consent", deps.ComplianceHandler.RevokeConsent)
			compliance.DELETE("/users/:user_id", deps.ComplianceHandler.DeleteUserData)
			compliance.GET("/retention", deps.ComplianceHandler.GetRetentionPolicy)
			compliance.PUT("/retention", deps.ComplianceHandler.UpdateRetentionPolicy)
			compliance.GET("/audit", deps.ComplianceHandler.GetAuditLogs)
		}
	}

	return r
}
