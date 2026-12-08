// Package compliance implements GDPR/SOC2 controls:
// consent management, data deletion, retention enforcement, and audit export.
package compliance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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
	ID          string     `json:"id"`
	UserID      string     `json:"user_id"`
	ConsentType string     `json:"consent_type"`
	Granted     bool       `json:"granted"`
	IPAddress   string     `json:"ip_address,omitempty"`
	UserAgent   string     `json:"user_agent,omitempty"`
	GrantedAt   *time.Time `json:"granted_at,omitempty"`
	RevokedAt   *time.Time `json:"revoked_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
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
	return resolveConsentLookup(granted, err)
}

func resolveConsentLookup(granted bool, err error) (bool, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil // no record = no consent
	}
	if err != nil {
		return false, fmt.Errorf("querying consent ledger: %w", err)
	}
	return granted, nil
}

// ─── Data Deletion (GDPR Right to Erasure) ────────────────────────────────────

// DeleteUserData permanently deletes all data for a user across sessions,
// events, reputation, consent, and org-scoped soft-uniqueness signals.
// Tables touched (org-scoped):
//
//	events, trust_history, sessions, consent_records, org_attacker_signals
//
// Global (entity_id = user): reputation, reputation_events
func (s *Service) DeleteUserData(ctx context.Context, orgID, userID string) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("starting transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		DELETE FROM org_attacker_signals
		WHERE organization_id = $1
		  AND last_session_id IN (
		      SELECT id FROM sessions WHERE organization_id = $1 AND user_id = $2
		  )`, orgID, userID)
	if err != nil {
		return fmt.Errorf("deleting org attacker signals: %w", err)
	}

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

	_, err = tx.Exec(ctx, `
		DELETE FROM reputation_events WHERE entity_type = 'user' AND entity_id = $1`,
		userID)
	if err != nil {
		return fmt.Errorf("deleting reputation events: %w", err)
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

// UserExport is a machine-readable dump for a subject (GDPR access / portability).
type UserExport struct {
	UserID         string                   `json:"user_id"`
	OrganizationID string                   `json:"organization_id"`
	ExportedAt     time.Time                `json:"exported_at"`
	Tables         map[string]int           `json:"tables_row_counts"`
	Sessions       []map[string]interface{} `json:"sessions"`
	Events         []map[string]interface{} `json:"events"`
	Consents       []ConsentRecord          `json:"consents"`
	Reputation     map[string]interface{}   `json:"reputation,omitempty"`
}

// ExportUserData returns sessions, events (scores only — raw media already stripped),
// consent, and reputation for a subject ID within the org.
func (s *Service) ExportUserData(ctx context.Context, orgID, userID string) (*UserExport, error) {
	out := &UserExport{
		UserID:         userID,
		OrganizationID: orgID,
		ExportedAt:     time.Now().UTC(),
		Tables:         map[string]int{},
		Sessions:       []map[string]interface{}{},
		Events:         []map[string]interface{}{},
	}

	sessRows, err := s.db.Query(ctx, `
		SELECT id, type, status, trust_score, risk_score, created_at, completed_at
		FROM sessions WHERE organization_id = $1 AND user_id = $2
		ORDER BY created_at DESC LIMIT 500`, orgID, userID)
	if err != nil {
		return nil, err
	}
	defer sessRows.Close()
	var sessionIDs []string
	for sessRows.Next() {
		var id, typ, status string
		var trust, risk *float64
		var created time.Time
		var completed *time.Time
		if err := sessRows.Scan(&id, &typ, &status, &trust, &risk, &created, &completed); err != nil {
			return nil, err
		}
		sessionIDs = append(sessionIDs, id)
		row := map[string]interface{}{
			"id": id, "type": typ, "status": status, "created_at": created,
		}
		if trust != nil {
			row["trust_score"] = *trust
		}
		if risk != nil {
			row["risk_score"] = *risk
		}
		if completed != nil {
			row["completed_at"] = *completed
		}
		out.Sessions = append(out.Sessions, row)
	}
	out.Tables["sessions"] = len(out.Sessions)

	if len(sessionIDs) > 0 {
		evRows, err := s.db.Query(ctx, `
			SELECT id, session_id, type, data, timestamp, created_at
			FROM events
			WHERE session_id = ANY($1)
			ORDER BY timestamp ASC LIMIT 5000`, sessionIDs)
		if err != nil {
			return nil, err
		}
		defer evRows.Close()
		for evRows.Next() {
			var id, sid, typ string
			var data []byte
			var ts, created time.Time
			if err := evRows.Scan(&id, &sid, &typ, &data, &ts, &created); err != nil {
				return nil, err
			}
			var payload map[string]interface{}
			_ = json.Unmarshal(data, &payload)
			// Defense in depth: never export raw media even if somehow stored.
			delete(payload, "image_b64")
			delete(payload, "audio_b64")
			delete(payload, "audio_pcm")
			out.Events = append(out.Events, map[string]interface{}{
				"id": id, "session_id": sid, "type": typ, "data": payload,
				"timestamp": ts, "created_at": created,
			})
		}
	}
	out.Tables["events"] = len(out.Events)

	consents, err := s.ListConsents(ctx, orgID, userID)
	if err != nil {
		return nil, err
	}
	out.Consents = consents
	out.Tables["consent_records"] = len(consents)

	var repID string
	var score float64
	var updated time.Time
	err = s.db.QueryRow(ctx, `
		SELECT id, score, updated_at FROM reputation
		WHERE entity_type = 'user' AND entity_id = $1`, userID).Scan(&repID, &score, &updated)
	if err == nil {
		out.Reputation = map[string]interface{}{"id": repID, "score": score, "updated_at": updated}
		out.Tables["reputation"] = 1
	}

	return out, nil
}

// ─── Retention Enforcement ────────────────────────────────────────────────────

// EnforceRetention deletes data that exceeds the org's configured retention period.
// This should be run periodically (e.g. daily by a cron job / worker ticker).
func (s *Service) EnforceRetention(ctx context.Context, orgID string) (deleted int64, err error) {
	pol, err := s.GetRetentionPolicy(ctx, orgID)
	if err != nil {
		return 0, fmt.Errorf("loading retention policy: %w", err)
	}
	sessionDays := pol.SessionRetentionDays
	eventDays := pol.EventRetentionDays
	if sessionDays <= 0 {
		sessionDays = 90
	}
	if eventDays <= 0 {
		eventDays = 90
	}

	eventCutoff := time.Now().UTC().AddDate(0, 0, -eventDays)
	sessionCutoff := time.Now().UTC().AddDate(0, 0, -sessionDays)

	result, err := s.db.Exec(ctx,
		"DELETE FROM events WHERE org_id = $1 AND created_at < $2",
		orgID, eventCutoff,
	)
	if err != nil {
		return 0, fmt.Errorf("deleting old events: %w", err)
	}
	deleted += result.RowsAffected()

	result, err = s.db.Exec(ctx, `
		DELETE FROM sessions
		WHERE organization_id = $1 AND status = 'completed' AND completed_at < $2`,
		orgID, sessionCutoff,
	)
	if err != nil {
		return deleted, fmt.Errorf("deleting old sessions: %w", err)
	}
	deleted += result.RowsAffected()

	if pol.AuditRetentionDays > 0 {
		auditCutoff := time.Now().UTC().AddDate(0, 0, -pol.AuditRetentionDays)
		result, err = s.db.Exec(ctx,
			"DELETE FROM audit_logs WHERE organization_id = $1 AND created_at < $2",
			orgID, auditCutoff,
		)
		if err != nil {
			return deleted, fmt.Errorf("deleting old audit logs: %w", err)
		}
		deleted += result.RowsAffected()
		result, err = s.db.Exec(ctx,
			"DELETE FROM operational_logs WHERE organization_id = $1 AND created_at < $2",
			orgID, auditCutoff,
		)
		if err != nil {
			return deleted, fmt.Errorf("deleting old operational logs: %w", err)
		}
		deleted += result.RowsAffected()
	}

	return deleted, nil
}

// EnforceRetentionAll runs retention for every org that has a policy row,
// and ensures every organization gets the default 90/90/365 policy if missing.
func (s *Service) EnforceRetentionAll(ctx context.Context) (orgs int, deleted int64, err error) {
	if err := s.EnsureDefaultsForAllOrgs(ctx); err != nil {
		return 0, 0, err
	}
	rows, err := s.db.Query(ctx, `SELECT organization_id FROM retention_policies`)
	if err != nil {
		return 0, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var orgID string
		if err := rows.Scan(&orgID); err != nil {
			return orgs, deleted, err
		}
		n, err := s.EnforceRetention(ctx, orgID)
		if err != nil {
			return orgs, deleted, fmt.Errorf("org %s: %w", orgID, err)
		}
		orgs++
		deleted += n
	}
	return orgs, deleted, rows.Err()
}

// EnsureDefaultsForAllOrgs inserts the default retention policy for orgs that lack one.
func (s *Service) EnsureDefaultsForAllOrgs(ctx context.Context) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO retention_policies (
			organization_id, session_retention_days, event_retention_days, audit_retention_days, store_raw_media, updated_at
		)
		SELECT o.id, 90, 90, 365, FALSE, NOW()
		FROM organizations o
		WHERE NOT EXISTS (
			SELECT 1 FROM retention_policies r WHERE r.organization_id = o.id
		)`)
	return err
}

// StoreRawMedia reports whether the org opted into retaining raw AV after scoring.
// Default is false (strip media).
func (s *Service) StoreRawMedia(ctx context.Context, orgID string) bool {
	pol, err := s.GetRetentionPolicy(ctx, orgID)
	if err != nil || pol == nil {
		return false
	}
	return pol.StoreRawMedia
}

// ─── Retention Policy ─────────────────────────────────────────────────────────

type RetentionPolicy struct {
	SessionRetentionDays int  `json:"session_retention_days"`
	EventRetentionDays   int  `json:"event_retention_days"`
	AuditRetentionDays   int  `json:"audit_retention_days"`
	StoreRawMedia        bool `json:"store_raw_media"`
}

// EventRetentionDuration is how long event-derived artifacts, including bot
// replay hashes, may be kept for this org. Missing policies use 90 days.
func (s *Service) EventRetentionDuration(ctx context.Context, orgID string) time.Duration {
	const fallback = 90 * 24 * time.Hour
	if s == nil || s.db == nil || orgID == "" {
		return fallback
	}
	pol, err := s.GetRetentionPolicy(ctx, orgID)
	if err != nil || pol == nil || pol.EventRetentionDays <= 0 {
		return fallback
	}
	return time.Duration(pol.EventRetentionDays) * 24 * time.Hour
}

func (s *Service) GetRetentionPolicy(ctx context.Context, orgID string) (*RetentionPolicy, error) {
	pol := &RetentionPolicy{}
	err := s.db.QueryRow(ctx, `
		SELECT session_retention_days, event_retention_days, audit_retention_days,
		       COALESCE(store_raw_media, false)
		FROM retention_policies WHERE organization_id = $1`, orgID).
		Scan(&pol.SessionRetentionDays, &pol.EventRetentionDays, &pol.AuditRetentionDays, &pol.StoreRawMedia)
	if errors.Is(err, pgx.ErrNoRows) {
		// Ensure a durable default row for dashboard / worker.
		defaultPolicy := RetentionPolicy{
			SessionRetentionDays: 90, EventRetentionDays: 90, AuditRetentionDays: 365, StoreRawMedia: false,
		}
		if err := s.UpdateRetentionPolicy(ctx, orgID, defaultPolicy); err != nil {
			return nil, fmt.Errorf("creating default retention policy: %w", err)
		}
		return &defaultPolicy, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying retention policy: %w", err)
	}
	return pol, nil
}

func (s *Service) UpdateRetentionPolicy(ctx context.Context, orgID string, pol RetentionPolicy) error {
	if pol.SessionRetentionDays <= 0 {
		pol.SessionRetentionDays = 90
	}
	if pol.EventRetentionDays <= 0 {
		pol.EventRetentionDays = 90
	}
	if pol.AuditRetentionDays <= 0 {
		pol.AuditRetentionDays = 365
	}
	_, err := s.db.Exec(ctx, `
		INSERT INTO retention_policies (
			organization_id, session_retention_days, event_retention_days, audit_retention_days, store_raw_media, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (organization_id)
		DO UPDATE SET session_retention_days = $2, event_retention_days = $3,
		              audit_retention_days = $4, store_raw_media = $5, updated_at = $6`,
		orgID, pol.SessionRetentionDays, pol.EventRetentionDays, pol.AuditRetentionDays, pol.StoreRawMedia,
		time.Now().UTC(),
	)
	return err
}
