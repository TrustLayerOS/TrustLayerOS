// Package compliance implements GDPR/SOC2 controls:
// consent management, data deletion, retention enforcement, and audit export.
package compliance

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Service handles all compliance operations.
type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

// ─── Consent ──────────────────────────────────────────────────────────────────

// GrantConsent records that a user has consented to a specific processing type.
func (s *Service) GrantConsent(ctx context.Context, orgID, userID, consentType, ipAddress, userAgent string) error {
	now := time.Now().UTC()
	_, err := s.db.Exec(ctx, `
		INSERT INTO consent_records (
			id, organization_id, user_id, consent_type,
			granted, ip_address, user_agent, granted_at, created_at
		) VALUES ($1,$2,$3,$4,true,$5,$6,$7,$8)
		ON CONFLICT (organization_id, user_id, consent_type)
		WHERE revoked_at IS NULL
		DO UPDATE SET granted = true, granted_at = $7, updated_at = $8`,
		"con_"+uuid.New().String(), orgID, userID, consentType,
		ipAddress, userAgent, now, now,
	)
	return err
}

// RevokeConsent marks a user's consent as revoked.
func (s *Service) RevokeConsent(ctx context.Context, orgID, userID, consentType string) error {
	_, err := s.db.Exec(ctx, `
		UPDATE consent_records
		SET revoked_at = $1
		WHERE organization_id = $2 AND user_id = $3
		  AND consent_type = $4 AND revoked_at IS NULL`,
		time.Now().UTC(), orgID, userID, consentType,
	)
	return err
}

// ConsentRecord is a grant stored in consent_records.
type ConsentRecord struct {
	ID           string     `json:"id"`
	UserID       string     `json:"user_id"`
	ConsentType  string     `json:"consent_type"`
	Granted      bool       `json:"granted"`
	IPAddress    string     `json:"ip_address,omitempty"`
	UserAgent    string     `json:"user_agent,omitempty"`
	GrantedAt    *time.Time `json:"granted_at,omitempty"`
	RevokedAt    *time.Time `json:"revoked_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

// ListConsents returns consent rows for an org, optionally filtered by user.
func (s *Service) ListConsents(ctx context.Context, orgID, userID string) ([]ConsentRecord, error) {
	q := `
		SELECT id, user_id, consent_type, granted,
		       COALESCE(ip_address, ''), COALESCE(user_agent, ''),
		       granted_at, revoked_at, created_at
		FROM consent_records
		WHERE organization_id = $1`
	args := []any{orgID}
	if userID != "" {
		q += ` AND user_id = $2`
		args = append(args, userID)
	}
	q += ` ORDER BY created_at DESC LIMIT 200`

	rows, err := s.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ConsentRecord
	for rows.Next() {
		var r ConsentRecord
		if err := rows.Scan(
			&r.ID, &r.UserID, &r.ConsentType, &r.Granted,
			&r.IPAddress, &r.UserAgent, &r.GrantedAt, &r.RevokedAt, &r.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	if out == nil {
		out = []ConsentRecord{}
	}
	return out, rows.Err()
}

// HasConsent checks whether a user has active consent for a processing type.
func (s *Service) HasConsent(ctx context.Context, orgID, userID, consentType string) (bool, error) {
	var granted bool
	err := s.db.QueryRow(ctx, `
		SELECT granted FROM consent_records
		WHERE organization_id = $1 AND user_id = $2
		  AND consent_type = $3 AND revoked_at IS NULL
		ORDER BY granted_at DESC LIMIT 1`,
		orgID, userID, consentType,
	).Scan(&granted)
	if err != nil {
		return false, nil // no record = no consent
	}
	return granted, nil
}

// ─── Data Deletion (GDPR Right to Erasure) ────────────────────────────────────

// DeleteUserData permanently deletes all data for a user across sessions,
// events, reputation, and consent records.
func (s *Service) DeleteUserData(ctx context.Context, orgID, userID string) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("starting transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Delete events for user's sessions
	_, err = tx.Exec(ctx, `
		DELETE FROM events
		WHERE session_id IN (
			SELECT id FROM sessions WHERE organization_id = $1 AND user_id = $2
		)`, orgID, userID)
	if err != nil {
		return fmt.Errorf("deleting events: %w", err)
	}

	// Delete trust history
	_, err = tx.Exec(ctx, `
		DELETE FROM trust_history
		WHERE session_id IN (
			SELECT id FROM sessions WHERE organization_id = $1 AND user_id = $2
		)`, orgID, userID)
	if err != nil {
		return fmt.Errorf("deleting trust history: %w", err)
	}

	// Delete sessions
	_, err = tx.Exec(ctx, `
		DELETE FROM sessions WHERE organization_id = $1 AND user_id = $2`,
		orgID, userID)
	if err != nil {
		return fmt.Errorf("deleting sessions: %w", err)
	}

	// Delete reputation
	_, err = tx.Exec(ctx, `
		DELETE FROM reputation WHERE entity_type = 'user' AND entity_id = $1`,
		userID)
	if err != nil {
		return fmt.Errorf("deleting reputation: %w", err)
	}

	// Delete consent records
	_, err = tx.Exec(ctx, `
		DELETE FROM consent_records WHERE organization_id = $1 AND user_id = $2`,
		orgID, userID)
	if err != nil {
		return fmt.Errorf("deleting consent: %w", err)
	}

	return tx.Commit(ctx)
}

// ─── Retention Enforcement ────────────────────────────────────────────────────

// EnforceRetention deletes data that exceeds the org's configured retention period.
// This should be run periodically (e.g. daily by a cron job).
func (s *Service) EnforceRetention(ctx context.Context, orgID string) (deleted int64, err error) {
	// Get retention policy
	var sessionDays, eventDays int
	row := s.db.QueryRow(ctx, `
		SELECT session_retention_days, event_retention_days
		FROM retention_policies WHERE organization_id = $1`, orgID)
	if err := row.Scan(&sessionDays, &eventDays); err != nil {
		sessionDays = 90
		eventDays = 90
	}

	eventCutoff := time.Now().UTC().AddDate(0, 0, -eventDays)
	sessionCutoff := time.Now().UTC().AddDate(0, 0, -sessionDays)

	// Delete old events
	result, err := s.db.Exec(ctx,
		"DELETE FROM events WHERE org_id = $1 AND created_at < $2",
		orgID, eventCutoff,
	)
	if err != nil {
		return 0, fmt.Errorf("deleting old events: %w", err)
	}
	deleted += result.RowsAffected()

	// Delete completed old sessions
	result, err = s.db.Exec(ctx, `
		DELETE FROM sessions
		WHERE organization_id = $1 AND status = 'completed' AND completed_at < $2`,
		orgID, sessionCutoff,
	)
	if err != nil {
		return deleted, fmt.Errorf("deleting old sessions: %w", err)
	}
	deleted += result.RowsAffected()

	return deleted, nil
}

// ─── Retention Policy ─────────────────────────────────────────────────────────

type RetentionPolicy struct {
	SessionRetentionDays int `json:"session_retention_days"`
	EventRetentionDays   int `json:"event_retention_days"`
	AuditRetentionDays   int `json:"audit_retention_days"`
}

func (s *Service) GetRetentionPolicy(ctx context.Context, orgID string) (*RetentionPolicy, error) {
	pol := &RetentionPolicy{}
	err := s.db.QueryRow(ctx, `
		SELECT session_retention_days, event_retention_days, audit_retention_days
		FROM retention_policies WHERE organization_id = $1`, orgID).
		Scan(&pol.SessionRetentionDays, &pol.EventRetentionDays, &pol.AuditRetentionDays)
	if err != nil {
		return &RetentionPolicy{SessionRetentionDays: 90, EventRetentionDays: 90, AuditRetentionDays: 365}, nil
	}
	return pol, nil
}

func (s *Service) UpdateRetentionPolicy(ctx context.Context, orgID string, pol RetentionPolicy) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO retention_policies (organization_id, session_retention_days, event_retention_days, audit_retention_days, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (organization_id)
		DO UPDATE SET session_retention_days = $2, event_retention_days = $3,
		              audit_retention_days = $4, updated_at = $5`,
		orgID, pol.SessionRetentionDays, pol.EventRetentionDays, pol.AuditRetentionDays,
		time.Now().UTC(),
	)
	return err
}
