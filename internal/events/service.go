package events

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/trustlayer/trustlayeros/internal/compliance"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/security"
	"go.uber.org/zap"
)

const streamName = "trustlayer:events"

var (
	ErrConsentRequired        = fmt.Errorf("consent_required")
	ErrSessionNotFound        = fmt.Errorf("session_not_found")
	ErrSessionOrgMismatch     = fmt.Errorf("session_org_mismatch")
	ErrSessionProjectMismatch = fmt.Errorf("session_project_mismatch")
	ErrChallengeRequired      = fmt.Errorf("challenge_required")
	ErrChallengeInvalid       = fmt.Errorf("challenge_invalid")
	ErrPasskeyUnsupported     = fmt.Errorf("passkey_verification_unsupported")
)

// Service handles event ingestion.
type Service struct {
	db         *pgxpool.Pool
	redis      *redis.Client
	logger     *zap.Logger
	consent    *compliance.Service
	enc        *security.Encryptor
	challenges *security.ChallengeIssuer
}

func NewService(db *pgxpool.Pool, rdb *redis.Client, logger *zap.Logger) *Service {
	return &Service{db: db, redis: rdb, logger: logger}
}

// WithPrivacy enables consent checks and feature encryption.
func (s *Service) WithPrivacy(consent *compliance.Service, enc *security.Encryptor) *Service {
	s.consent = consent
	s.enc = enc
	return s
}

// WithChallenges enables server-issued liveness challenge verification.
func (s *Service) WithChallenges(ch *security.ChallengeIssuer) *Service {
	s.challenges = ch
	return s
}

// Ingest validates, persists, and enqueues an event for processing.
func (s *Service) Ingest(ctx context.Context, event *domain.Event) error {
	if err := s.validate(event); err != nil {
		return fmt.Errorf("invalid event: %w", err)
	}
	if err := s.authorizeAndMinimize(ctx, event); err != nil {
		return err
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

// SignalRow is one org event after raw media is removed.
type SignalRow struct {
	ID        string                 `json:"id"`
	SessionID string                 `json:"session_id"`
	ProjectID string                 `json:"project_id,omitempty"`
	Type      string                 `json:"type"`
	Timestamp string                 `json:"timestamp"`
	Summary   string                 `json:"summary"`
	Data      map[string]interface{} `json:"data"`
}

// ListForOrg returns recent events for one organization. typeFilter is comma-separated.
func (s *Service) ListForOrg(ctx context.Context, orgID, projectID, typeFilter string, limit int) ([]SignalRow, error) {
	if limit <= 0 || limit > 200 {
		limit = 80
	}
	q := `
		SELECT e.id, e.session_id, COALESCE(s.project_id, ''), e.type, e.data, e.timestamp
		FROM events e
		JOIN sessions s ON s.id = e.session_id
		WHERE e.org_id = $1 AND ($2 = '' OR s.project_id = $2)`
	args := []any{orgID, projectID}
	if types := splitTypes(typeFilter); len(types) > 0 {
		q += ` AND e.type = ANY($3)`
		args = append(args, types)
		q += ` ORDER BY e.timestamp DESC LIMIT $4`
		args = append(args, limit)
	} else {
		q += ` ORDER BY e.timestamp DESC LIMIT $3`
		args = append(args, limit)
	}
	rows, err := s.db.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("listing signals: %w", err)
	}
	defer rows.Close()
	var out []SignalRow
	for rows.Next() {
		var id, sessionID, projectID, typ string
		var raw []byte
		var stamp time.Time
		if err := rows.Scan(&id, &sessionID, &projectID, &typ, &raw, &stamp); err != nil {
			return nil, err
		}
		data := map[string]interface{}{}
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, &data)
		}
		data = PublicData(data)
		out = append(out, SignalRow{
			ID:        id,
			SessionID: sessionID,
			ProjectID: projectID,
			Type:      typ,
			Timestamp: stamp.UTC().Format(time.RFC3339),
			Summary:   Summarize(typ, data),
			Data:      data,
		})
	}
	if out == nil {
		out = []SignalRow{}
	}
	return out, rows.Err()
}

func splitTypes(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var out []string
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func (s *Service) validate(e *domain.Event) error {
	if e.SessionID == "" {
		return fmt.Errorf("session_id is required")
	}
	if e.Type == "" {
		return fmt.Errorf("event type is required")
	}
	if !e.Timestamp.IsZero() {
		if err := security.ValidateTimestamp(e.Timestamp, 5*time.Minute); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) authorizeAndMinimize(ctx context.Context, event *domain.Event) error {
	if event.Data == nil {
		event.Data = map[string]interface{}{}
	}

	if err := s.assertSessionOrg(ctx, event.SessionID, event.OrgID, event.ProjectID); err != nil {
		return err
	}

	// Client scores already stripped in the handler before ML; strip again if missed.
	StripClientAuthScores(event.Data)

	// Challenge binding is performed in the HTTP handler before ML scoring.
	// Here we only enforce the fail-closed motion rule if challenges are unset.
	if s.challenges == nil {
		if event.Type == domain.EventTypeLivenessPassed {
			if motion, _ := event.Data["motion"].(map[string]interface{}); motion == nil || len(motion) == 0 {
				if bound, _ := event.Data["challenge_bound"].(bool); !bound {
					return ErrChallengeRequired
				}
			}
		}
	} else if event.Type == domain.EventTypeLivenessPassed || event.Type == domain.EventTypeLivenessFailed {
		if bound, _ := event.Data["challenge_bound"].(bool); !bound {
			return ErrChallengeRequired
		}
	}

	if NeedsBiometricConsent(event.Type) {
		ok := false
		userID := ""
		if s.consent != nil && event.OrgID != "" {
			userID = s.sessionUser(ctx, event.SessionID)
			if userID != "" {
				granted, err := s.consent.HasConsent(ctx, event.OrgID, userID, "biometric")
				if err != nil {
					// Fail closed: a consent-ledger outage must not look like a soft deny.
					return fmt.Errorf("consent_lookup_failed: %w", err)
				}
				ok = granted
			}
		}
		// Attested consent is accepted when there is no ledger, or when the session
		// has no subject to attach a stored grant to (dashboard scenes).
		if !ok && (s.consent == nil || userID == "") {
			ok = EventConsentAttested(event.Data)
		}
		if !ok {
			return ErrConsentRequired
		}
		// Default for new orgs: strip image_b64 / audio_* after server scoring.
		// Opt-in via retention_policies.store_raw_media = true.
		storeRaw := s.consent != nil && event.OrgID != "" && s.consent.StoreRawMedia(ctx, event.OrgID)
		if !storeRaw {
			event.Data = SanitizeBiometricData(event.Data, s.enc)
		} else if s.enc != nil {
			feats, has := event.Data["ml_features"]
			if has && feats != nil {
				if raw, err := json.Marshal(feats); err == nil {
					if cipher, err := s.enc.Encrypt(raw); err == nil {
						delete(event.Data, "ml_features")
						event.Data["ml_features_enc"] = cipher
					}
				}
			}
		}
	}
	return nil
}

func (s *Service) assertSessionOrg(ctx context.Context, sessionID, orgID, projectID string) error {
	if s.db == nil || sessionID == "" {
		return nil
	}
	var owner, ownerProjectID string
	err := s.db.QueryRow(ctx, `SELECT organization_id, COALESCE(project_id, '') FROM sessions WHERE id = $1`, sessionID).Scan(&owner, &ownerProjectID)
	if err != nil {
		return ErrSessionNotFound
	}
	if orgID != "" && owner != orgID {
		return ErrSessionOrgMismatch
	}
	if projectID != "" && ownerProjectID != projectID {
		return ErrSessionProjectMismatch
	}
	return nil
}

func (s *Service) sessionUser(ctx context.Context, sessionID string) string {
	if s.db == nil {
		return ""
	}
	var uid string
	_ = s.db.QueryRow(ctx, `SELECT COALESCE(user_id, '') FROM sessions WHERE id = $1`, sessionID).Scan(&uid)
	return uid
}
