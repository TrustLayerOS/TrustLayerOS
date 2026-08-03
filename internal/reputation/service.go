package reputation

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/trustlayer/trustlayeros/internal/domain"
)

// Service manages entity reputation scores.
type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

// Get retrieves the reputation record for an entity, or returns a neutral default.
func (s *Service) Get(ctx context.Context, entityType domain.ReputationEntityType, entityID string) (*domain.ReputationRecord, error) {
	row := s.db.QueryRow(ctx, `
		SELECT id, entity_type, entity_id, score, updated_at
		FROM reputation
		WHERE entity_type = $1 AND entity_id = $2`,
		string(entityType), entityID,
	)

	rec := &domain.ReputationRecord{}
	err := row.Scan(&rec.ID, &rec.EntityType, &rec.EntityID, &rec.Score, &rec.UpdatedAt)
	if err != nil {
		// Return neutral reputation for new entities
		return &domain.ReputationRecord{
			EntityType: entityType,
			EntityID:   entityID,
			Score:      50.0,
		}, nil
	}
	return rec, nil
}

// Update adjusts an entity's reputation score by delta, clamped to [0, 100].
func (s *Service) Update(ctx context.Context, entityType domain.ReputationEntityType, entityID string, delta float64, reason string) error {
	rec, err := s.Get(ctx, entityType, entityID)
	if err != nil {
		return err
	}

	newScore := math.Max(0, math.Min(100, rec.Score+delta))
	now := time.Now().UTC()

	if rec.ID == "" {
		// Insert new record
		_, err = s.db.Exec(ctx, `
			INSERT INTO reputation (id, entity_type, entity_id, score, updated_at)
			VALUES ($1, $2, $3, $4, $5)`,
			"rep_"+uuid.New().String(),
			string(entityType), entityID, newScore, now,
		)
	} else {
		// Update existing
		_, err = s.db.Exec(ctx, `
			UPDATE reputation SET score = $1, updated_at = $2
			WHERE entity_type = $3 AND entity_id = $4`,
			newScore, now, string(entityType), entityID,
		)
	}
	if err != nil {
		return fmt.Errorf("updating reputation: %w", err)
	}

	// Log the event
	_, _ = s.db.Exec(ctx, `
		INSERT INTO reputation_events (id, entity_type, entity_id, delta, reason, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		"repevt_"+uuid.New().String(),
		string(entityType), entityID, delta, reason, now,
	)

	return nil
}

// AdjustAfterSession applies reputation changes based on session outcome.
func (s *Service) AdjustAfterSession(ctx context.Context, userID string, trustScore, riskScore float64) error {
	var delta float64
	var reason string

	switch {
	case riskScore >= 80:
		delta = -15
		reason = "Session flagged as high risk"
	case riskScore >= 50:
		delta = -5
		reason = "Moderate risk detected in session"
	case trustScore >= 90:
		delta = +5
		reason = "High-trust session completed"
	case trustScore >= 70:
		delta = +2
		reason = "Normal session completed"
	default:
		delta = 0
		reason = "Session completed; no change"
	}

	if userID != "" && delta != 0 {
		return s.Update(ctx, domain.ReputationEntityUser, userID, delta, reason)
	}
	return nil
}
