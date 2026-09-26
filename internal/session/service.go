package session

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/trustlayer/trustlayeros/internal/domain"
)

// Service manages trust session lifecycle.
type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

type CreateSessionInput struct {
	OrganizationID string
	UserID         string
	Type           domain.SessionType
	Modules        []string
	RiskThreshold  int
	Metadata       map[string]interface{}
}

// Create starts a new trust evaluation session.
func (s *Service) Create(ctx context.Context, input CreateSessionInput) (*domain.Session, error) {
	if input.RiskThreshold == 0 {
		input.RiskThreshold = 70
	}
	if len(input.Modules) == 0 {
		input.Modules = defaultModulesFor(input.Type)
	}

	now := time.Now().UTC()
	session := &domain.Session{
		ID:             "sess_" + uuid.New().String(),
		OrganizationID: input.OrganizationID,
		UserID:         input.UserID,
		Type:           input.Type,
		Status:         domain.SessionStatusCreated,
		Modules:        input.Modules,
		RiskThreshold:  input.RiskThreshold,
		Metadata:       input.Metadata,
		ExpiresAt:      now.Add(24 * time.Hour),
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	_, err := s.db.Exec(ctx, `
		INSERT INTO sessions (
			id, organization_id, user_id, type, status,
			modules, risk_threshold, metadata, expires_at, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		session.ID, session.OrganizationID, session.UserID,
		string(session.Type), string(session.Status),
		session.Modules, session.RiskThreshold,
		session.Metadata, session.ExpiresAt,
		session.CreatedAt, session.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("inserting session: %w", err)
	}

	// Transition to active immediately
	if err := s.updateStatus(ctx, session.ID, domain.SessionStatusActive); err != nil {
		return nil, err
	}
	session.Status = domain.SessionStatusActive

	return session, nil
}

// Get retrieves a session by ID.
func (s *Service) Get(ctx context.Context, sessionID string) (*domain.Session, error) {
	row := s.db.QueryRow(ctx, `
		SELECT id, organization_id, user_id, type, status,
		       modules, risk_threshold, expires_at, created_at, updated_at, completed_at
		FROM sessions WHERE id = $1`, sessionID)

	session := &domain.Session{}
	var userID *string
	var completedAt *time.Time
	err := row.Scan(
		&session.ID, &session.OrganizationID, &userID,
		&session.Type, &session.Status,
		&session.Modules, &session.RiskThreshold,
		&session.ExpiresAt, &session.CreatedAt, &session.UpdatedAt, &completedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("querying session %s: %w", sessionID, err)
	}
	if userID != nil {
		session.UserID = *userID
	}
	session.CompletedAt = completedAt
	return session, nil
}

// UpdateScores updates the trust and risk scores on a session.
func (s *Service) UpdateScores(ctx context.Context, sessionID string, trust *domain.TrustScore, risk *domain.RiskScore) error {
	now := time.Now().UTC()
	_, err := s.db.Exec(ctx, `
		UPDATE sessions
		SET trust_score = $1, risk_score = $2, updated_at = $3
		WHERE id = $4`,
		trust.Score, risk.Score, now, sessionID,
	)
	return err
}

// SaveDecision stores the latest recommendation and first reason on the session.
func (s *Service) SaveDecision(ctx context.Context, sessionID, recommendation, topReason string, trust *domain.TrustScore, risk *domain.RiskScore) error {
	now := time.Now().UTC()
	_, err := s.db.Exec(ctx, `
		UPDATE sessions
		SET trust_score = $1, risk_score = $2, updated_at = $3,
		    metadata = COALESCE(metadata, '{}'::jsonb) || jsonb_build_object('recommendation', $4::text, 'top_reason', $5::text)
		WHERE id = $6`,
		trust.Score, risk.Score, now, recommendation, topReason, sessionID,
	)
	return err
}

// Complete finalises a session and records the final evaluation.
func (s *Service) Complete(ctx context.Context, sessionID string) (*domain.Session, error) {
	session, err := s.Get(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if session.Status == domain.SessionStatusCompleted {
		return session, nil // idempotent
	}

	now := time.Now().UTC()
	_, err = s.db.Exec(ctx, `
		UPDATE sessions
		SET status = $1, completed_at = $2, updated_at = $3
		WHERE id = $4`,
		string(domain.SessionStatusCompleted), now, now, sessionID,
	)
	if err != nil {
		return nil, fmt.Errorf("completing session: %w", err)
	}
	session.Status = domain.SessionStatusCompleted
	session.CompletedAt = &now
	return session, nil
}

func (s *Service) updateStatus(ctx context.Context, sessionID string, status domain.SessionStatus) error {
	_, err := s.db.Exec(ctx,
		"UPDATE sessions SET status = $1, updated_at = $2 WHERE id = $3",
		string(status), time.Now().UTC(), sessionID,
	)
	return err
}

func defaultModulesFor(t domain.SessionType) []string {
	switch t {
	case domain.SessionTypeInterview, domain.SessionTypeUserVerification:
		return []string{"interview", "deepfake", "bot"}
	case domain.SessionTypeTransaction:
		return []string{"fraud", "bot", "anomaly"}
	case domain.SessionTypeAuthentication:
		return []string{"interview", "bot", "deepfake"}
	case domain.SessionTypeAgent:
		return []string{"agent", "bot", "spam"}
	default:
		return []string{"interview", "deepfake", "bot"}
	}
}
