package api

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/trustlayer/trustlayeros/internal/api/handlers"
	"github.com/trustlayer/trustlayeros/internal/api/middleware"
	"github.com/trustlayer/trustlayeros/internal/auth"
	"github.com/trustlayer/trustlayeros/internal/security"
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
	ProjectHandler    *handlers.ProjectHandler
	AccountHandler    *handlers.AccountHandler
	OrgHandler        *handlers.OrgHandler
	StreamHandler     *handlers.StreamHandler
	AlertHandler      *handlers.AlertHandler
	ComplianceHandler *handlers.ComplianceHandler
	AnalyticsHandler  *handlers.AnalyticsHandler
	PageViewHandler   *handlers.PageViewHandler
	ModelsHandler     *handlers.ModelsHandler
	PlatformHandler   *handlers.PlatformHandler
	UserSvc           *auth.UserService
	APIKeySvc         *auth.APIKeyService
	JWTSvc            *auth.JWTService
	Redis             *redis.Client
	Logger            *zap.Logger
	RateLimit         int
	Replay            *security.ReplayProtector
	OpLogs            *security.OpLogger
	CorsOrigins       []string
}

// SetupRouter creates and configures the gin router.
func SetupRouter(deps RouterDeps) *gin.Engine {
	r := gin.New()

	r.Use(gin.Recovery())
	r.Use(middleware.Logger(deps.Logger))
	r.Use(middleware.CORS(deps.CorsOrigins))

	// Liveness / readiness / status — no auth
	r.GET("/health", handlers.Health)
	r.GET("/ready", handlers.Ready)
	r.GET("/status", handlers.Status)
	r.GET("/", handlers.Health)

	rateMW := middleware.RateLimit(deps.Redis, deps.RateLimit, time.Minute)
	authMW := middleware.Auth(deps.APIKeySvc, deps.JWTSvc)

	// ── Public account auth (no API key / JWT required) ─────────────────────
	accountPublic := r.Group("/v1/account")
	accountPublic.Use(rateMW)
	{
		accountPublic.POST("/signup", deps.AccountHandler.Signup)
		accountPublic.POST("/login", deps.AccountHandler.Login)
		accountPublic.GET("/invites/:token", deps.AccountHandler.GetInvite)
		accountPublic.POST("/invites/:token/accept", deps.AccountHandler.AcceptInvite)
	}

	v1 := r.Group("/v1")
	{
		v1.Use(authMW, rateMW, middleware.Operational(deps.OpLogs))

		// ── Account (user JWT) ────────────────────────────────────────────
		account := v1.Group("/account")
		account.Use(middleware.RequireUserJWT(deps.UserSvc))
		{
			account.GET("/me", deps.AccountHandler.Me)
			account.POST("/switch-org", deps.AccountHandler.SwitchOrg)
		}

		// ── Organization / team (user JWT + RBAC) ─────────────────────────
		org := v1.Group("/org")
		org.Use(middleware.RequireUserJWT(deps.UserSvc))
		{
			org.GET("", deps.OrgHandler.GetOrg)
			org.GET("/members", middleware.RequireAnyRole(auth.RolesAll...), deps.OrgHandler.ListMembers)
			org.PUT("/members/:id", middleware.RequireAnyRole(auth.RolesAdmin...), deps.OrgHandler.UpdateMember)
			org.DELETE("/members/:id", middleware.RequireAnyRole(auth.RolesAdmin...), deps.OrgHandler.RemoveMember)
			org.GET("/invites", middleware.RequireAnyRole(auth.RolesAdmin...), deps.OrgHandler.ListInvites)
			org.POST("/invites", middleware.RequireAnyRole(auth.RolesAdmin...), deps.OrgHandler.CreateInvite)
			org.DELETE("/invites/:id", middleware.RequireAnyRole(auth.RolesAdmin...), deps.OrgHandler.RevokeInvite)
		}

		// ── Auth (API keys / service tokens) ──────────────────────────────
		authRoutes := v1.Group("/auth")
		authRoutes.Use(middleware.RequireSecretKey())
		authRoutes.Use(middleware.RequireAnyRole(auth.RolesIntegrations...))
		{
			authRoutes.GET("/keys", middleware.RequireAnyRole(auth.RolesAll...), deps.AuthHandler.ListKeys)
			authRoutes.POST("/keys", deps.AuthHandler.GenerateKeys)
			authRoutes.POST("/keys/rotate", deps.AuthHandler.RotateKeys)
			authRoutes.DELETE("/keys/:id", deps.AuthHandler.RevokeKey)
			authRoutes.POST("/token", deps.AuthHandler.IssueToken)
		}

		// ── Projects ──────────────────────────────────────────────────────
		if deps.ProjectHandler != nil {
			projects := v1.Group("/projects")
			projects.Use(middleware.RequireUserJWT(deps.UserSvc))
			{
				projects.GET("", middleware.RequireAnyRole(auth.RolesAll...), deps.ProjectHandler.List)
				projects.GET("/:id", middleware.RequireAnyRole(auth.RolesAll...), deps.ProjectHandler.Get)
				projects.POST("", middleware.RequireAnyRole(auth.RolesIntegrations...), deps.ProjectHandler.Create)
				projects.PUT("/:id", middleware.RequireAnyRole(auth.RolesIntegrations...), deps.ProjectHandler.Update)
				projects.DELETE("/:id", middleware.RequireAnyRole(auth.RolesIntegrations...), deps.ProjectHandler.Archive)
				projects.POST("/:id/restore", middleware.RequireAnyRole(auth.RolesIntegrations...), deps.ProjectHandler.Restore)
			}
			v1.GET("/integration", deps.ProjectHandler.CurrentIntegration)
		}

		// ── Sessions ──────────────────────────────────────────────────────
		v1.GET("/sessions", middleware.RequireAnyRole(auth.RolesAll...), deps.SessionHandler.ListSessions)
		v1.POST("/sessions", deps.SessionHandler.CreateSession) // SDK / public+secret keys
		v1.GET("/sessions/:id", middleware.RequireAnyRole(auth.RolesAll...), deps.SessionHandler.GetSession)
		v1.GET("/sessions/:id/events", middleware.RequireAnyRole(auth.RolesAll...), deps.SessionHandler.ListSessionEvents)
		v1.POST("/sessions/:id/complete", deps.SessionHandler.CompleteSession)
		v1.POST("/sessions/:id/review", middleware.RequireAnyRole(auth.RolesOpsWrite...), deps.SessionHandler.ReviewSession)
		v1.GET("/reviews/export", middleware.RequireAnyRole(auth.RolesAll...), deps.SessionHandler.ExportReviews)
		v1.POST("/sessions/:id/liveness/challenge", deps.SessionHandler.IssueLivenessChallenge)
		v1.POST("/sessions/:id/passkey/challenge", deps.SessionHandler.IssuePasskeyChallenge)
		v1.POST("/sessions/:id/bot/challenge", deps.SessionHandler.IssueBotChallenge)
		v1.GET("/sessions/:id/stream", middleware.RequireAnyRole(auth.RolesAll...), deps.StreamHandler.StreamSession)

		// ── Events ────────────────────────────────────────────────────────
		v1.GET("/events", middleware.RequireAnyRole(auth.RolesAll...), deps.EventHandler.ListSignals)
		v1.POST("/events", middleware.ReplayGuard(deps.Replay), deps.EventHandler.IngestEvent)
		v1.POST("/events/batch", middleware.ReplayGuard(deps.Replay), deps.EventHandler.IngestBatch)

		v1.GET("/logs", middleware.RequireAnyRole(auth.RolesAll...), handlers.NewLogsHandler(deps.OpLogs).List)
		if deps.PageViewHandler != nil {
			v1.POST("/pageviews", deps.PageViewHandler.Track)
			v1.GET("/analytics/pageviews", middleware.RequireAnyRole(auth.RolesAll...), deps.PageViewHandler.Analytics)
		}

		// ── Trust Intelligence ────────────────────────────────────────────
		v1.GET("/trust/:session_id", middleware.RequireAnyRole(auth.RolesAll...), deps.TrustHandler.GetTrustScore)
		v1.GET("/risk/:session_id", middleware.RequireAnyRole(auth.RolesAll...), deps.TrustHandler.GetRiskScore)
		v1.POST("/evaluate", deps.TrustHandler.Evaluate)

		// ── Webhooks (secret key or integrations roles) ───────────────────
		webhooks := v1.Group("/webhooks")
		webhooks.Use(middleware.RequireSecretKey())
		{
			webhooks.GET("", middleware.RequireAnyRole(auth.RolesAll...), deps.WebhookHandler.List)
			webhooks.GET("/:id/deliveries", middleware.RequireAnyRole(auth.RolesAll...), deps.WebhookHandler.GetDeliveries)
			webhooks.POST("", middleware.RequireAnyRole(auth.RolesIntegrations...), deps.WebhookHandler.Register)
			webhooks.DELETE("/:id", middleware.RequireAnyRole(auth.RolesIntegrations...), deps.WebhookHandler.Delete)
		}

		// ── Policies ──────────────────────────────────────────────────────
		policies := v1.Group("/policies")
		policies.Use(middleware.RequireSecretKey())
		{
			policies.GET("", middleware.RequireAnyRole(auth.RolesAll...), deps.PolicyHandler.List)
			policies.POST("", middleware.RequireAnyRole(auth.RolesIntegrations...), deps.PolicyHandler.Create)
			policies.PUT("/:id", middleware.RequireAnyRole(auth.RolesIntegrations...), deps.PolicyHandler.Update)
			policies.DELETE("/:id", middleware.RequireAnyRole(auth.RolesIntegrations...), deps.PolicyHandler.Delete)
		}

		// ── Alerts ────────────────────────────────────────────────────────
		alerts := v1.Group("/alerts")
		{
			alerts.GET("", middleware.RequireAnyRole(auth.RolesAll...), deps.AlertHandler.List)
			alerts.POST("/:id/resolve", middleware.RequireAnyRole(auth.RolesOpsWrite...), deps.AlertHandler.Resolve)
		}

		// ── Analytics ─────────────────────────────────────────────────────
		v1.GET("/analytics/overview", middleware.RequireAnyRole(auth.RolesAll...), deps.AnalyticsHandler.Overview)

		// ── ML Model Registry ─────────────────────────────────────────────
		v1.GET("/models", middleware.RequireAnyRole(auth.RolesAll...), deps.ModelsHandler.List)
		v1.GET("/models/runtime", middleware.RequireAnyRole(auth.RolesAll...), deps.ModelsHandler.Runtime)
		v1.GET("/models/metrics/summary", middleware.RequireAnyRole(auth.RolesAll...), deps.ModelsHandler.MetricsSummary)
		v1.GET("/models/thresholds", middleware.RequireAnyRole(auth.RolesAll...), deps.ModelsHandler.Thresholds)
		v1.POST("/models/:name/versions/:version/shadow", middleware.RequireAnyRole(auth.RolesOpsWrite...), deps.ModelsHandler.EnableShadow)
		v1.POST("/models/:name/versions/:version/rollback", middleware.RequireAnyRole(auth.RolesOpsWrite...), deps.ModelsHandler.Rollback)

		// ── Compliance ────────────────────────────────────────────────────
		compliance := v1.Group("/compliance")
		compliance.Use(middleware.RequireSecretKey())
		{
			compliance.GET("/consent", middleware.RequireAnyRole(auth.RolesComplianceRead...), deps.ComplianceHandler.ListConsents)
			compliance.POST("/consent", middleware.RequireAnyRole(auth.RolesAdmin...), deps.ComplianceHandler.GrantConsent)
			compliance.DELETE("/consent", middleware.RequireAnyRole(auth.RolesAdmin...), deps.ComplianceHandler.RevokeConsent)
			compliance.DELETE("/users/:user_id", middleware.RequireAnyRole(auth.RolesAdmin...), deps.ComplianceHandler.DeleteUserData)
			compliance.GET("/users/:user_id/export", middleware.RequireAnyRole(auth.RolesComplianceRead...), deps.ComplianceHandler.ExportUserData)
			compliance.GET("/retention", middleware.RequireAnyRole(auth.RolesComplianceRead...), deps.ComplianceHandler.GetRetentionPolicy)
			compliance.PUT("/retention", middleware.RequireAnyRole(auth.RolesAdmin...), deps.ComplianceHandler.UpdateRetentionPolicy)
			compliance.GET("/audit", middleware.RequireAnyRole(auth.RoleAdmin, auth.RoleAnalyst), deps.ComplianceHandler.GetAuditLogs)
		}

		// ── Platform HQ (TrustLayer operators only) ───────────────────────
		if deps.PlatformHandler != nil && deps.UserSvc != nil {
			hq := v1.Group("/platform")
			hq.Use(middleware.RequirePlatformAdmin(deps.UserSvc))
			{
				hq.GET("/overview", deps.PlatformHandler.Overview)
				hq.GET("/tenants", deps.PlatformHandler.ListTenants)
				hq.GET("/tenants/:id", deps.PlatformHandler.GetTenant)
				hq.GET("/tenants/:id/members", deps.PlatformHandler.ListMembers)
				hq.GET("/tenants/:id/users", deps.PlatformHandler.ListEndUsers)
				hq.GET("/sessions", deps.PlatformHandler.ListSessions)
				hq.GET("/sessions/:id", deps.PlatformHandler.GetSession)
				hq.GET("/ml", deps.PlatformHandler.MLRuntime)
				hq.GET("/events", deps.PlatformHandler.ListEvents)
				hq.GET("/users", deps.PlatformHandler.ListUsers)
				hq.GET("/logs", deps.PlatformHandler.ListLogs)
			}
		}
	}

	return r
}
