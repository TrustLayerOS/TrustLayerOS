package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/trustlayer/trustlayeros/internal/analytics"
	"github.com/trustlayer/trustlayeros/internal/compliance"
	"github.com/trustlayer/trustlayeros/internal/config"
	"github.com/trustlayer/trustlayeros/internal/db"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/engine/modules"
	"github.com/trustlayer/trustlayeros/internal/engine/risk"
	"github.com/trustlayer/trustlayeros/internal/engine/trust"
	"github.com/trustlayer/trustlayeros/internal/events"
	"github.com/trustlayer/trustlayeros/internal/mlclient"
	"github.com/trustlayer/trustlayeros/internal/modules/agent"
	"github.com/trustlayer/trustlayeros/internal/modules/bot"
	"github.com/trustlayer/trustlayeros/internal/reputation"
	"github.com/trustlayer/trustlayeros/internal/session"
	"go.uber.org/zap"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("loading config", zap.Error(err))
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Database
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Fatal("connecting to database", zap.Error(err))
	}
	defer pool.Close()

	// Redis
	opts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		logger.Fatal("parsing redis URL", zap.Error(err))
	}
	rdb := redis.NewClient(opts)
	defer rdb.Close()

	// Services
	eventsSvc := events.NewService(pool, rdb, logger)
	sessionSvc := session.NewService(pool)
	moduleClient := mlclient.New(cfg.MLServiceURL).
		WithToken(cfg.MLToken).
		WithCircuitBreaker(5, 30*time.Second)
	moduleRunner := modules.NewRunnerWithClient(moduleClient)
	reputationSvc := reputation.NewService(pool)
	trustScorer := trust.NewScorer()
	riskScorer := risk.NewScorer()
	chWriter := analytics.NewWriter(cfg.ClickHouseURL, logger)

	// Event handler: update session scores + write to ClickHouse
	scoreUpdater := func(ctx context.Context, event *domain.Event) error {
		// Write raw event to ClickHouse analytics
		dataJSON, _ := json.Marshal(event.Data)
		chWriter.WriteEvent(ctx, analytics.EventRow{
			ID:        event.ID,
			SessionID: event.SessionID,
			OrgID:     event.OrgID,
			Type:      string(event.Type),
			Data:      string(dataJSON),
			Processed: true,
			Timestamp: event.Timestamp,
			CreatedAt: event.CreatedAt,
		})

		// Recalculate scores
		evts, err := eventsSvc.GetBySession(ctx, event.SessionID)
		if err != nil {
			return fmt.Errorf("fetching session events: %w", err)
		}

		sess, err := sessionSvc.Get(ctx, event.SessionID)
		if err != nil {
			return fmt.Errorf("fetching session: %w", err)
		}

		rep, _ := reputationSvc.Get(ctx, domain.ReputationEntityUser, sess.UserID)
		trustScore := trustScorer.Score(evts, rep)
		riskScore := riskScorer.Score(evts, rep)
		_ = moduleRunner.Run(ctx, sess, evts, sess.Modules)

		if err := sessionSvc.UpdateScores(ctx, event.SessionID, &trustScore, &riskScore); err != nil {
			logger.Warn("updating session scores", zap.Error(err), zap.String("session_id", event.SessionID))
		}

		// Write trust history snapshot to ClickHouse
		chWriter.WriteTrustHistory(ctx, analytics.TrustHistoryRow{
			ID:          "th_" + uuid.New().String(),
			SessionID:   event.SessionID,
			OrgID:       event.OrgID,
			UserID:      sess.UserID,
			TrustScore:  trustScore.Score,
			RiskScore:   riskScore.Score,
			SessionType: string(sess.Type),
			CreatedAt:   time.Now().UTC(),
		})

		logger.Debug("session scores updated",
			zap.String("session_id", event.SessionID),
			zap.Float64("trust", trustScore.Score),
			zap.Float64("risk", riskScore.Score),
		)
		return nil
	}

	// Start processor
	processor := events.NewProcessor(rdb, logger, scoreUpdater)
	complianceSvc := compliance.NewService(pool)
	bot.ConfigureSharedReplay(rdb, complianceSvc.EventRetentionDuration)
	agent.ConfigureSharedSwarm(rdb, complianceSvc.EventRetentionDuration)

	logger.Info("event worker starting")

	// Run in goroutine so we can catch signals
	go processor.Run(ctx)

	// Enforce per-org retention policies on a ticker (defaults applied for missing rows).
	go func() {
		run := func() {
			orgs, deleted, err := complianceSvc.EnforceRetentionAll(ctx)
			if err != nil {
				logger.Warn("retention enforcement failed", zap.Error(err))
				return
			}
			logger.Info("retention enforced", zap.Int("orgs", orgs), zap.Int64("rows_deleted", deleted))
		}
		run()
		t := time.NewTicker(1 * time.Hour)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				run()
			}
		}
	}()

	// Wait for shutdown signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("worker shutting down")
	cancel()
}
