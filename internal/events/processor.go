package events

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"go.uber.org/zap"
)

// Processor reads events from the Redis stream and drives trust re-evaluation.
type Processor struct {
	redis    *redis.Client
	logger   *zap.Logger
	handlers []EventHandler
}

// EventHandler is called for each processed event.
type EventHandler func(ctx context.Context, event *domain.Event) error

func NewProcessor(rdb *redis.Client, logger *zap.Logger, handlers ...EventHandler) *Processor {
	return &Processor{
		redis:    rdb,
		logger:   logger,
		handlers: handlers,
	}
}

// Run starts the event processing loop. It blocks until ctx is cancelled.
func (p *Processor) Run(ctx context.Context) {
	p.logger.Info("event processor started", zap.String("stream", streamName))

	// Create consumer group (ignore BUSYGROUP error if it already exists)
	_ = p.redis.XGroupCreateMkStream(ctx, streamName, "workers", "0").Err()

	for {
		select {
		case <-ctx.Done():
			p.logger.Info("event processor shutting down")
			return
		default:
			p.processBatch(ctx)
		}
	}
}

func (p *Processor) processBatch(ctx context.Context) {
	entries, err := p.redis.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    "workers",
		Consumer: "worker-1",
		Streams:  []string{streamName, ">"},
		Count:    50,
		Block:    2 * time.Second,
	}).Result()

	if err == redis.Nil || (err != nil && err.Error() == "redis: nil") {
		return // no messages, normal
	}
	if err != nil {
		p.logger.Error("reading from Redis stream", zap.Error(err))
		time.Sleep(1 * time.Second)
		return
	}

	for _, stream := range entries {
		for _, msg := range stream.Messages {
			p.processMessage(ctx, msg)
		}
	}
}

func (p *Processor) processMessage(ctx context.Context, msg redis.XMessage) {
	payloadStr, ok := msg.Values["payload"].(string)
	if !ok {
		p.logger.Warn("invalid event payload in stream", zap.String("id", msg.ID))
		p.ack(ctx, msg.ID)
		return
	}

	var event domain.Event
	if err := json.Unmarshal([]byte(payloadStr), &event); err != nil {
		p.logger.Error("unmarshalling event", zap.Error(err), zap.String("msg_id", msg.ID))
		p.ack(ctx, msg.ID)
		return
	}

	for _, handler := range p.handlers {
		if err := handler(ctx, &event); err != nil {
			p.logger.Error("event handler error",
				zap.String("event_id", event.ID),
				zap.Error(err),
			)
		}
	}

	p.ack(ctx, msg.ID)
}

func (p *Processor) ack(ctx context.Context, msgID string) {
	if err := p.redis.XAck(ctx, streamName, "workers", msgID).Err(); err != nil {
		p.logger.Warn("failed to ack message", zap.String("msg_id", msgID), zap.Error(err))
	}
}
