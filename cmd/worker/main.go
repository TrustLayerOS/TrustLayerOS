package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/redis/go-redis/v9"
	"github.com/trustlayer/trustlayeros/internal/config"
	"github.com/trustlayer/trustlayeros/internal/db"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/engine/risk"
	"github.com/trustlayer/trustlayeros/internal/engine/trust"
	"github.com/trustlayer/trustlayeros/internal/events"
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
	reputationSvc := reputation.NewService(pool)
	trustScorer := trust.NewScorer()
	riskScorer := risk.NewScorer()

	// Event handler: update session scores in real-time after each event
	scoreUpdater := func(ctx context.Context, event *domain.Event) error {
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

		if err := sessionSvc.UpdateScores(ctx, event.SessionID, &trustScore, &riskScore); err != nil {
			logger.Warn("updating session scores", zap.Error(err), zap.String("session_id", event.SessionID))
		}

		logger.Debug("session scores updated",
			zap.String("session_id", event.SessionID),
			zap.Float64("trust", trustScore.Score),
			zap.Float64("risk", riskScore.Score),
		)
		return nil
	}

	// Start processor
	processor := events.NewProcessor(rdb, logger, scoreUpdater)

	logger.Info("event worker starting")

	// Run in goroutine so we can catch signals
	go processor.Run(ctx)

	// Wait for shutdown signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("worker shutting down")
	cancel()
}
