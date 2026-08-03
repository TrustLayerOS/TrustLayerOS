package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"go.uber.org/zap"
)

const streamName = "trustlayer:events"

// Service handles event ingestion.
type Service struct {
	db     *pgxpool.Pool
	redis  *redis.Client
	logger *zap.Logger
}

func NewService(db *pgxpool.Pool, rdb *redis.Client, logger *zap.Logger) *Service {
	return &Service{db: db, redis: rdb, logger: logger}
}

// Ingest validates, persists, and enqueues an event for processing.
func (s *Service) Ingest(ctx context.Context, event *domain.Event) error {
	if err := s.validate(event); err != nil {
		return fmt.Errorf("invalid event: %w", err)
	}

	// Assign ID and timestamps if not set
	if event.ID == "" {
		event.ID = "evt_" + uuid.New().String()
	}
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now().UTC()
	}
	event.CreatedAt = time.Now().UTC()

	// Persist to PostgreSQL
	dataJSON, err := json.Marshal(event.Data)
	if err != nil {
		return fmt.Errorf("marshalling event data: %w", err)
	}

	_, err = s.db.Exec(ctx, `
		INSERT INTO events (id, session_id, org_id, type, data, processed, timestamp, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		event.ID, event.SessionID, event.OrgID,
		string(event.Type), dataJSON,
		false, event.Timestamp, event.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("persisting event: %w", err)
	}

	// Enqueue to Redis stream for async processing
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshalling event: %w", err)
	}

	err = s.redis.XAdd(ctx, &redis.XAddArgs{
		Stream: streamName,
		Values: map[string]interface{}{
			"event_id":   event.ID,
			"session_id": event.SessionID,
			"org_id":     event.OrgID,
			"type":       string(event.Type),
			"payload":    string(payload),
		},
	}).Err()
	if err != nil {
		// Log but don't fail — event is already in DB
		s.logger.Warn("failed to enqueue event to Redis stream",
			zap.String("event_id", event.ID),
			zap.Error(err),
		)
	}

	return nil
}

// GetBySession returns all events for a session.
func (s *Service) GetBySession(ctx context.Context, sessionID string) ([]*domain.Event, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, session_id, org_id, type, data, processed, timestamp, created_at
		FROM events WHERE session_id = $1
		ORDER BY timestamp ASC`, sessionID)
	if err != nil {
		return nil, fmt.Errorf("querying events: %w", err)
	}
	defer rows.Close()

	var events []*domain.Event
	for rows.Next() {
		ev := &domain.Event{}
		var dataJSON []byte
		if err := rows.Scan(
			&ev.ID, &ev.SessionID, &ev.OrgID,
			&ev.Type, &dataJSON, &ev.Processed,
			&ev.Timestamp, &ev.CreatedAt,
		); err != nil {
			return nil, err
		}
		if len(dataJSON) > 0 {
			_ = json.Unmarshal(dataJSON, &ev.Data)
		}
		events = append(events, ev)
	}
	return events, nil
}

func (s *Service) validate(e *domain.Event) error {
	if e.SessionID == "" {
		return fmt.Errorf("session_id is required")
	}
	if e.Type == "" {
		return fmt.Errorf("event type is required")
	}
	return nil
}
