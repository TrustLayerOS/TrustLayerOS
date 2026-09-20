package uniqueness

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/eventdata"
)

// Service stores org-scoped soft uniqueness signals.
// This is NOT proof of personhood (Worldcoin). It only flags repeat devices /
// behavior fingerprints inside a single customer organization.
type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

// Signal is one org-scoped attacker hint.
type Signal struct {
	Type      string  `json:"signal_type"`
	Key       string  `json:"signal_key"`
	RiskScore float64 `json:"risk_score"`
	HitCount  int     `json:"hit_count"`
}

// Lookup returns matching signals for the device/behavior keys present on this session.
func (s *Service) Lookup(ctx context.Context, orgID string, events []*domain.Event, metadata map[string]interface{}) []Signal {
	if s == nil || s.db == nil || orgID == "" {
		return nil
	}
	deviceKey, behaviorKey := extractKeys(events, metadata)
	var out []Signal
	for _, pair := range []struct{ typ, key string }{
		{"device", deviceKey},
		{"behavior", behaviorKey},
	} {
		if pair.key == "" {
			continue
		}
		var risk float64
		var hits int
		err := s.db.QueryRow(ctx, `
			SELECT risk_score, hit_count FROM org_attacker_signals
			WHERE organization_id = $1 AND signal_type = $2 AND signal_key = $3`,
			orgID, pair.typ, pair.key,
		).Scan(&risk, &hits)
		if err != nil {
			continue
		}
		out = append(out, Signal{Type: pair.typ, Key: pair.key, RiskScore: risk, HitCount: hits})
	}
	return out
}

// RecordFromSession upserts signals when a session looks risky / synthetic.
// Safe no-op when fingerprints are absent.
func (s *Service) RecordFromSession(ctx context.Context, orgID, sessionID string, events []*domain.Event, metadata map[string]interface{}, deepfakeRisk, riskScore float64) error {
	if s == nil || s.db == nil || orgID == "" {
		return nil
	}
	// Only record when the session looks adversarial — avoid branding every device.
	if deepfakeRisk < 0.55 && riskScore < 70 {
		return nil
	}
	deviceKey, behaviorKey := extractKeys(events, metadata)
	risk := math.Max(deepfakeRisk*100, riskScore)
	now := time.Now().UTC()
	for _, pair := range []struct{ typ, key string }{
		{"device", deviceKey},
		{"behavior", behaviorKey},
	} {
		if pair.key == "" {
			continue
		}
		if err := s.upsert(ctx, orgID, sessionID, pair.typ, pair.key, risk, now); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) upsert(ctx context.Context, orgID, sessionID, typ, key string, risk float64, now time.Time) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO org_attacker_signals (
			id, organization_id, signal_type, signal_key, risk_score, hit_count, last_session_id, last_seen_at, created_at
		) VALUES ($1,$2,$3,$4,$5,1,$6,$7,$7)
		ON CONFLICT (organization_id, signal_type, signal_key)
		DO UPDATE SET
			risk_score = GREATEST(org_attacker_signals.risk_score, EXCLUDED.risk_score),
			hit_count = org_attacker_signals.hit_count + 1,
			last_session_id = EXCLUDED.last_session_id,
			last_seen_at = EXCLUDED.last_seen_at`,
		"oas_"+uuid.New().String(), orgID, typ, key, risk, sessionID, now,
	)
	if err != nil {
		return fmt.Errorf("upsert org attacker signal: %w", err)
	}
	return nil
}

// DeleteForUser removes signals last tied to sessions owned by userID (best-effort GDPR).
func (s *Service) DeleteForOrgUser(ctx context.Context, orgID, userID string) error {
	if s == nil || s.db == nil {
		return nil
	}
	_, err := s.db.Exec(ctx, `
		DELETE FROM org_attacker_signals
		WHERE organization_id = $1
		  AND last_session_id IN (
		      SELECT id FROM sessions WHERE organization_id = $1 AND user_id = $2
		  )`, orgID, userID)
	return err
}

func extractKeys(events []*domain.Event, metadata map[string]interface{}) (deviceKey, behaviorKey string) {
	if metadata != nil {
		if v, ok := eventdata.String(metadata["device_id"]); ok {
			deviceKey = hashKey(v)
		} else if v, ok := eventdata.String(metadata["fingerprint"]); ok {
			deviceKey = hashKey(v)
		}
	}
	var windowSwitches int
	for _, ev := range events {
		if ev == nil || ev.Data == nil {
			continue
		}
		if deviceKey == "" {
			if v, ok := eventdata.String(ev.Data["device_id"]); ok {
				deviceKey = hashKey(v)
			} else if v, ok := eventdata.String(ev.Data["fingerprint"]); ok {
				deviceKey = hashKey(v)
			} else if v, ok := eventdata.String(ev.Data["device_fingerprint"]); ok {
				deviceKey = hashKey(v)
			}
		}
		switch ev.Type {
		case domain.EventTypeWindowSwitch, domain.EventTypeBrowserChanged, domain.EventTypeDeviceChange:
			windowSwitches++
		}
	}
	if windowSwitches >= 8 {
		behaviorKey = hashKey(fmt.Sprintf("window_burst:%d", windowSwitches/4*4))
	}
	return deviceKey, behaviorKey
}

func hashKey(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:16]) // 128-bit truncate for storage size
}
