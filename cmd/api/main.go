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
	"github.com/trustlayer/trustlayeros/internal/alerts"
	"github.com/trustlayer/trustlayeros/internal/analytics"
	"github.com/trustlayer/trustlayeros/internal/api"
	"github.com/trustlayer/trustlayeros/internal/api/handlers"
	"github.com/trustlayer/trustlayeros/internal/auth"
	"github.com/trustlayer/trustlayeros/internal/compliance"
	"github.com/trustlayer/trustlayeros/internal/config"
	"github.com/trustlayer/trustlayeros/internal/db"
	"github.com/trustlayer/trustlayeros/internal/engine/evaluate"
	"github.com/trustlayer/trustlayeros/internal/engine/modules"
	"github.com/trustlayer/trustlayeros/internal/engine/policy"
	"github.com/trustlayer/trustlayeros/internal/engine/risk"
	"github.com/trustlayer/trustlayeros/internal/engine/trust"
	"github.com/trustlayer/trustlayeros/internal/events"
	"github.com/trustlayer/trustlayeros/internal/mail"
	"github.com/trustlayer/trustlayeros/internal/mlclient"
	"github.com/trustlayer/trustlayeros/internal/models"
	"github.com/trustlayer/trustlayeros/internal/modules/agent"
	"github.com/trustlayer/trustlayeros/internal/modules/bot"
	"github.com/trustlayer/trustlayeros/internal/platform"
	"github.com/trustlayer/trustlayeros/internal/reputation"
	"github.com/trustlayer/trustlayeros/internal/security"
	"github.com/trustlayer/trustlayeros/internal/session"
	"github.com/trustlayer/trustlayeros/internal/uniqueness"
	"github.com/trustlayer/trustlayeros/internal/webhook"
	"go.uber.org/zap"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("loading config", zap.Error(err))
	}
	logger.Info("config loaded", zap.String("env", cfg.Environment), zap.String("port", cfg.Port))

	ctx := context.Background()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Fatal("connecting to database", zap.Error(err))
	}
	defer pool.Close()
	logger.Info("database connected")

	rdb, err := connectRedis(cfg.RedisURL)
	if err != nil {
		logger.Fatal("connecting to redis", zap.Error(err))
	}
	defer rdb.Close()
	logger.Info("redis connected")

	// ── Core services ─────────────────────────────────────────────────────────
	apiKeySvc := auth.NewAPIKeyService(pool)
	jwtSvc := auth.NewJWTService(cfg.JWTSecret)
	userSvc := auth.NewUserService(pool, jwtSvc)
	mailer := mail.NewSender(mail.Config{
		Host:     cfg.SMTPHost,
		Port:     cfg.SMTPPort,
		From:     cfg.SMTPFrom,
		User:     cfg.SMTPUser,
		Password: cfg.SMTPPassword,
	})
	sessionSvc := session.NewService(pool)
	complianceSvc := compliance.NewService(pool)
	var enc *security.Encryptor
	if key := cfg.EncryptionKey; key != "" {
		enc, _ = security.NewEncryptor(security.DeriveKey(key))
	} else if cfg.IsDevelopment() {
		enc, _ = security.NewEncryptor(security.DeriveKey(cfg.APIKeySecret))
	}
	eventsSvc := events.NewService(pool, rdb, logger).WithPrivacy(complianceSvc, enc)
	trustScorer := trust.NewScorer()
	riskScorer := risk.NewScorer()
	policyEngine := policy.NewEngine(pool)
	reputationSvc := reputation.NewService(pool)
	webhookSvc := webhook.NewService(pool, logger)
	replaySvc := security.NewReplayProtector(rdb)
	challengeSvc := security.NewChallengeIssuer(rdb)
	eventsSvc = eventsSvc.WithChallenges(challengeSvc)
	auditLogger := security.NewAuditLogger(pool, logger)
	opLogger := security.NewOpLogger(pool, logger)
	alertSvc := alerts.NewService(pool, webhookSvc, logger)
	analyticsQuery := analytics.NewQueryService(pool)
	modelsSvc := models.NewService(pool, cfg.MLServiceURL)

	moduleClient := mlclient.New(cfg.MLServiceURL).
		WithToken(cfg.MLToken).
		WithCircuitBreaker(5, 30*time.Second)
	moduleRunner := modules.NewRunnerWithClient(moduleClient)
	bot.ConfigureSharedReplay(rdb, complianceSvc.EventRetentionDuration)
	agent.ConfigureSharedSwarm(rdb, complianceSvc.EventRetentionDuration)
	uniquenessSvc := uniqueness.NewService(pool)
	evaluator := evaluate.New(trustScorer, riskScorer, policyEngine, reputationSvc, moduleRunner).
		WithUniqueness(uniquenessSvc).
		WithRegistry(modelsSvc).
		WithAlerts(alertSvc)

	if err := apiKeySvc.EnsureDemoKeys(ctx, cfg.DemoOrgID, cfg.DemoPublicKey, cfg.DemoSecretKey, cfg.DemoSurfacesEnabled()); err != nil {
		logger.Warn("seeding demo api keys", zap.Error(err))
	}

	if err := userSvc.EnsureDemoUser(ctx, cfg.DemoOrgID, "Demo Org", cfg.DemoUserEmail, cfg.DemoUserPassword, cfg.DemoSurfacesEnabled()); err != nil {
		logger.Warn("seeding demo console login", zap.Error(err))
	} else if cfg.DemoSurfacesEnabled() {
		logger.Info("demo login ready",
			zap.String("org", cfg.DemoOrgID),
			zap.String("email", cfg.DemoUserEmail),
			zap.String("dashboard", cfg.DashboardURL),
		)
	}

	if err := modelsSvc.EnsureDefaults(ctx); err != nil {
		logger.Warn("seeding model registry", zap.Error(err))
	}

	if err := userSvc.EnsurePlatformSchema(ctx); err != nil {
		logger.Warn("platform schema", zap.Error(err))
	}
	// Never auto-grant platform admin outside development (second arg = grantFirstUser).
	if err := userSvc.EnsurePlatformAdmins(ctx, config.SplitEmails(cfg.PlatformAdmins), cfg.IsDevelopment()); err != nil {
		logger.Warn("granting platform admins", zap.Error(err))
	}

	handlers.SetHealthDeps(handlers.HealthDeps{
		DB:    pool,
		Redis: rdb,
		MLURL: cfg.MLServiceURL,
	})

	// ── Handlers ──────────────────────────────────────────────────────────────
	sessionHandler := handlers.NewSessionHandler(
		sessionSvc, eventsSvc, evaluator, webhookSvc, pool,
	).WithChallenges(challengeSvc)
	eventHandler := handlers.NewEventHandler(eventsSvc, moduleClient).WithChallenges(challengeSvc)
	trustHandler := handlers.NewTrustHandler(sessionSvc, eventsSvc, trustScorer, riskScorer, reputationSvc, evaluator, webhookSvc)
	webhookHandler := handlers.NewWebhookHandler(webhookSvc)
	policyHandler := handlers.NewPolicyHandler(pool)
	authHandler := handlers.NewAuthHandler(apiKeySvc, jwtSvc, pool).WithAudit(auditLogger)
	projectHandler := handlers.NewProjectHandler(pool)
	pageViewHandler := handlers.NewPageViewHandler(pool)
	accountHandler := handlers.NewAccountHandler(userSvc, mailer, cfg.DashboardURL, logger)
	orgHandler := handlers.NewOrgHandler(userSvc, mailer, cfg.DashboardURL, logger)
	streamHandler := handlers.NewStreamHandler(sessionSvc, eventsSvc, evaluator)
	alertHandler := handlers.NewAlertHandler(alertSvc)
	complianceHandler := handlers.NewComplianceHandler(complianceSvc, auditLogger)
	analyticsHandler := handlers.NewAnalyticsHandler(analyticsQuery)
	modelsHandler := handlers.NewModelsHandler(modelsSvc).WithML(moduleClient)
	platformSvc := platform.NewService(pool, auditLogger)
	platformHandler := handlers.NewPlatformHandler(platformSvc, auditLogger).WithML(moduleClient)

	router := api.SetupRouter(api.RouterDeps{
		SessionHandler:    sessionHandler,
		EventHandler:      eventHandler,
		TrustHandler:      trustHandler,
		WebhookHandler:    webhookHandler,
		PolicyHandler:     policyHandler,
		AuthHandler:       authHandler,
		ProjectHandler:    projectHandler,
		AccountHandler:    accountHandler,
		OrgHandler:        orgHandler,
		StreamHandler:     streamHandler,
		AlertHandler:      alertHandler,
		ComplianceHandler: complianceHandler,
		AnalyticsHandler:  analyticsHandler,
		PageViewHandler:   pageViewHandler,
		ModelsHandler:     modelsHandler,
		PlatformHandler:   platformHandler,
		UserSvc:           userSvc,
		APIKeySvc:         apiKeySvc,
		JWTSvc:            jwtSvc,
		Redis:             rdb,
		Logger:            logger,
		RateLimit:         cfg.RateLimitRequests,
		Replay:            replaySvc,
		OpLogs:            opLogger,
		CorsOrigins:       cfg.CorsOriginList(),
	})

	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second, // SSE streams need longer write timeout
		IdleTimeout:  60 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		logger.Info("server starting", zap.String("addr", server.Addr))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	<-quit
	logger.Info("shutting down...")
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

// connectPool exposes the pool for handlers that need direct DB access.
func connectPool(pool *pgxpool.Pool) *pgxpool.Pool { return pool }
