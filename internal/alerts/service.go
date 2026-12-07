// Package alerts generates and manages trust/risk alerts.
package alerts

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/webhook"
	"go.uber.org/zap"
)

// Alert mirrors the alerts table.
type Alert struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organization_id"`
	ProjectID      string    `json:"project_id,omitempty"`
	SessionID      string    `json:"session_id,omitempty"`
	UserID         string    `json:"user_id,omitempty"`
	Severity       string    `json:"severity"` // critical | high | medium | low
	Type           string    `json:"type"`
	Title          string    `json:"title"`
	Description    string    `json:"description,omitempty"`
	RiskScore      float64   `json:"risk_score,omitempty"`
	Signals        []string  `json:"signals"`
	Status         string    `json:"status"` // open | investigating | resolved
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Service manages alert creation and retrieval.
type Service struct {
	db         *pgxpool.Pool
	webhookSvc *webhook.Service
	logger     *zap.Logger
}

func NewService(db *pgxpool.Pool, webhookSvc *webhook.Service, logger *zap.Logger) *Service {
	return &Service{db: db, webhookSvc: webhookSvc, logger: logger}
}

// EvaluateAndCreate checks alert rules for an org and creates alerts if thresholds are breached.
func (s *Service) EvaluateAndCreate(ctx context.Context, orgID, sessionID, userID string, trust domain.TrustScore, risk domain.RiskScore) {
	rules, err := s.loadRules(ctx, orgID)
	if err != nil {
		s.logger.Warn("loading alert rules", zap.Error(err))
		return
	}

	for _, rule := range rules {
		if !rule.Enabled {
			continue
		}

		var val float64
		switch rule.ConditionField {
		case "risk_score":
			val = risk.Score
		case "trust_score":
			val = trust.Score
		}

		triggered := false
		switch rule.ConditionOp {
		case "gte":
			triggered = val >= rule.Threshold
		case "gt":
			triggered = val > rule.Threshold
		case "lte":
			triggered = val <= rule.Threshold
		case "lt":
			triggered = val < rule.Threshold
		}

		if !triggered {
			continue
		}

		title := fmt.Sprintf("%s threshold breached: %.0f", rule.ConditionField, val)
		a := &Alert{
			ID:             "alert_" + uuid.New().String(),
			OrganizationID: orgID,
			SessionID:      sessionID,
			UserID:         userID,
			Severity:       rule.Severity,
			Type:           alertTypeFromField(rule.ConditionField),
			Title:          title,
			RiskScore:      risk.Score,
			Signals:        risk.Factors,
			Status:         "open",
		}

		if err := s.create(ctx, a); err != nil {
			s.logger.Error("creating alert", zap.Error(err))
			continue
		}

		// Fire webhook
		s.webhookSvc.Dispatch(ctx, orgID, "risk.detected", map[string]interface{}{
			"alert_id":   a.ID,
			"session_id": sessionID,
			"risk_score": risk.Score,
			"severity":   a.Severity,
			"reason":     title,
		})
	}
}

// List returns paginated alerts for an organization or one of its projects.
func (s *Service) List(ctx context.Context, orgID, projectID, status string, limit, offset int) ([]*Alert, error) {
	if limit == 0 {
		limit = 50
	}

	query := `SELECT a.id, a.organization_id, COALESCE(s.project_id, ''), a.session_id, a.user_id,
	          a.severity, a.type, a.title, a.description, a.risk_score, a.status, a.created_at, a.updated_at
	          FROM alerts a
	          LEFT JOIN sessions s ON s.id = a.session_id AND s.organization_id = a.organization_id
	          WHERE a.organization_id = $1 AND ($2 = '' OR s.project_id = $2)`
	args := []interface{}{orgID, projectID}

	if status != "" {
		query += fmt.Sprintf(" AND a.status = $%d", len(args)+1)
		args = append(args, status)
	}
	query += fmt.Sprintf(" ORDER BY a.created_at DESC LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	args = append(args, limit, offset)

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []*Alert
	for rows.Next() {
		a := &Alert{}
		var sessionID, userID, desc *string
		var projectID string
		var riskScore *float64
		if err := rows.Scan(
			&a.ID, &a.OrganizationID, &projectID, &sessionID, &userID,
			&a.Severity, &a.Type, &a.Title, &desc, &riskScore,
			&a.Status, &a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			continue
		}
		a.ProjectID = projectID
		if sessionID != nil {
			a.SessionID = *sessionID
		}
		if userID != nil {
			a.UserID = *userID
		}
		if desc != nil {
			a.Description = *desc
		}
		if riskScore != nil {
			a.RiskScore = *riskScore
		}
		alerts = append(alerts, a)
	}
	return alerts, nil
}

// Resolve marks an alert as resolved.
func (s *Service) Resolve(ctx context.Context, orgID, alertID, resolvedBy string, notes string) error {
	now := time.Now().UTC()
	_, err := s.db.Exec(ctx, `
		UPDATE alerts SET status = 'resolved', resolved_by = $1, resolved_at = $2,
		notes = $3, updated_at = $4
		WHERE id = $5 AND organization_id = $6`,
		resolvedBy, now, notes, now, alertID, orgID,
	)
	return err
}

// RecordDecision opens one alert for a blocked, review, or alert policy decision.
// A second evaluate of the same session and shield does not add another open row.
func (s *Service) RecordDecision(ctx context.Context, orgID, sessionID, userID, shield, title string, risk float64, reasons []string, severity string) {
	if s == nil || orgID == "" || sessionID == "" {
		return
	}
	if reasons == nil {
		reasons = []string{}
	}
	var existing int
	if err := s.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM alerts
		WHERE organization_id = $1 AND session_id = $2 AND type = $3 AND status = 'open'`,
		orgID, sessionID, shield,
	).Scan(&existing); err != nil || existing > 0 {
		return
	}
	if err := s.create(ctx, &Alert{
		ID:             "alert_" + uuid.New().String(),
		OrganizationID: orgID,
		SessionID:      sessionID,
		UserID:         userID,
		Severity:       severity,
		Type:           shield,
		Title:          title,
		RiskScore:      risk,
		Signals:        reasons,
		Status:         "open",
	}); err != nil {
		s.logger.Warn("recording policy alert", zap.Error(err))
	}
}

func (s *Service) create(ctx context.Context, a *Alert) error {
	now := time.Now().UTC()
	a.CreatedAt = now
	a.UpdatedAt = now

	_, err := s.db.Exec(ctx, `
		INSERT INTO alerts (id, organization_id, session_id, user_id, severity, type, title, risk_score, signals, status, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		a.ID, a.OrganizationID, a.SessionID, a.UserID,
		a.Severity, a.Type, a.Title, a.RiskScore, a.Signals,
		a.Status, a.CreatedAt, a.UpdatedAt,
	)
	return err
}

type alertRule struct {
	ConditionField string
	ConditionOp    string
	Threshold      float64
	Severity       string
	Enabled        bool
}

func (s *Service) loadRules(ctx context.Context, orgID string) ([]alertRule, error) {
	rows, err := s.db.Query(ctx, `
		SELECT condition_field, condition_op, threshold, severity, enabled
		FROM alert_rules WHERE organization_id = $1`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rules []alertRule
	for rows.Next() {
		var r alertRule
		if err := rows.Scan(&r.ConditionField, &r.ConditionOp, &r.Threshold, &r.Severity, &r.Enabled); err == nil {
			rules = append(rules, r)
		}
	}
	return rules, nil
}

func alertTypeFromField(field string) string {
	switch field {
	case "risk_score":
		return "risk"
	case "trust_score":
		return "behavior"
	default:
		return "system"
	}
}
