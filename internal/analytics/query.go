package analytics

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Overview is the dashboard analytics payload.
type Overview struct {
	Summary         Summary              `json:"summary"`
	Trend           []TrendPoint         `json:"trend"`
	Modules         []ModuleStat         `json:"modules"`
	Recommendations []RecommendationStat `json:"recommendations"`
	TopSignals      []SignalStat         `json:"top_signals"`
	PeriodDays      int                  `json:"period_days"`
}

type Summary struct {
	AvgTrust           float64 `json:"avg_trust"`
	ScoredSessions     int64   `json:"scored_sessions"`
	AvgTrustDelta      float64 `json:"avg_trust_delta"`
	AvgRisk            float64 `json:"avg_risk"`
	VerifiedUsers      int64   `json:"verified_users"`
	VerifiedPct        float64 `json:"verified_pct"`
	RiskEvents         int64   `json:"risk_events"`
	RiskEventsDeltaPct float64 `json:"risk_events_delta_pct"`
	HighRiskSessions   int64   `json:"high_risk_sessions"`
	TotalSessions      int64   `json:"total_sessions"`
	CompletedSessions  int64   `json:"completed_sessions"`
}

type TrendPoint struct {
	Date     string  `json:"date"`
	Label    string  `json:"label"`
	AvgTrust float64 `json:"avg_trust"`
	AvgRisk  float64 `json:"avg_risk"`
	Sessions int64   `json:"sessions"`
}

type ModuleStat struct {
	Module  string `json:"module"`
	Flagged int64  `json:"flagged"`
	Total   int64  `json:"total"`
}

type SignalStat struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

type RecommendationStat struct {
	Recommendation string `json:"recommendation"`
	Count          int64  `json:"count"`
}

// QueryService reads analytics from Postgres (source of truth for ops data).
type QueryService struct {
	db *pgxpool.Pool
}

func NewQueryService(db *pgxpool.Pool) *QueryService {
	return &QueryService{db: db}
}

// GetOverview aggregates trust/risk/session analytics for an organization.
func (s *QueryService) GetOverview(ctx context.Context, orgID string, days int) (*Overview, error) {
	return s.GetProjectOverview(ctx, orgID, "", days)
}

// GetProjectOverview aggregates analytics for an organization or one of its projects.
func (s *QueryService) GetProjectOverview(ctx context.Context, orgID, projectID string, days int) (*Overview, error) {
	if days <= 0 || days > 90 {
		days = 7
	}

	now := time.Now().UTC()
	periodStart := now.AddDate(0, 0, -days)
	prevStart := periodStart.AddDate(0, 0, -days)

	summary, err := s.summary(ctx, orgID, projectID, periodStart, prevStart, now)
	if err != nil {
		return nil, err
	}

	trend, err := s.trend(ctx, orgID, projectID, periodStart, days)
	if err != nil {
		return nil, err
	}

	modules, err := s.modules(ctx, orgID, projectID, periodStart)
	if err != nil {
		return nil, err
	}

	signals, err := s.topSignals(ctx, orgID, projectID, periodStart)
	if err != nil {
		return nil, err
	}

	recs, err := s.recommendations(ctx, orgID, projectID, periodStart)
	if err != nil {
		return nil, err
	}

	return &Overview{
		Summary:         *summary,
		Trend:           trend,
		Modules:         modules,
		Recommendations: recs,
		TopSignals:      signals,
		PeriodDays:      days,
	}, nil
}

func (s *QueryService) summary(ctx context.Context, orgID, projectID string, start, prevStart, end time.Time) (*Summary, error) {
	var cur struct {
		total, completed, scored, verified, highRisk int64
		avgTrust, avgRisk                             *float64
	}
	err := s.db.QueryRow(ctx, `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE status = 'completed'),
			COUNT(*) FILTER (WHERE trust_score IS NOT NULL),
			COUNT(*) FILTER (WHERE trust_score IS NOT NULL AND trust_score >= 70),
			COUNT(*) FILTER (WHERE risk_score IS NOT NULL AND risk_score >= 70),
			AVG(trust_score),
			AVG(risk_score)
		FROM sessions
		WHERE organization_id = $1 AND created_at >= $2 AND created_at < $3
		  AND ($4 = '' OR project_id = $4)`,
		orgID, start, end, projectID,
	).Scan(&cur.total, &cur.completed, &cur.scored, &cur.verified, &cur.highRisk, &cur.avgTrust, &cur.avgRisk)
	if err != nil {
		return nil, fmt.Errorf("summary current: %w", err)
	}

	var prevAvgTrust *float64
	_ = s.db.QueryRow(ctx, `
		SELECT AVG(trust_score) FROM sessions
		WHERE organization_id = $1 AND created_at >= $2 AND created_at < $3
		  AND ($4 = '' OR project_id = $4)`,
		orgID, prevStart, start, projectID,
	).Scan(&prevAvgTrust)

	var riskEvents, prevRiskEvents int64
	// alerts table may be missing if 003 wasn't applied — ignore errors
	_ = s.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM alerts a
		LEFT JOIN sessions s ON s.id = a.session_id
		WHERE a.organization_id = $1 AND a.created_at >= $2 AND a.created_at < $3
		  AND ($4 = '' OR s.project_id = $4)`,
		orgID, start, end, projectID,
	).Scan(&riskEvents)
	_ = s.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM alerts a
		LEFT JOIN sessions s ON s.id = a.session_id
		WHERE a.organization_id = $1 AND a.created_at >= $2 AND a.created_at < $3
		  AND ($4 = '' OR s.project_id = $4)`,
		orgID, prevStart, start, projectID,
	).Scan(&prevRiskEvents)

	// Fall back to high-risk sessions as "risk events" when no alerts
	if riskEvents == 0 && prevRiskEvents == 0 {
		riskEvents = cur.highRisk
		_ = s.db.QueryRow(ctx, `
			SELECT COUNT(*) FILTER (WHERE risk_score IS NOT NULL AND risk_score >= 70)
			FROM sessions
			WHERE organization_id = $1 AND created_at >= $2 AND created_at < $3
			  AND ($4 = '' OR project_id = $4)`,
			orgID, prevStart, start, projectID,
		).Scan(&prevRiskEvents)
	}

	avgTrust := 0.0
	if cur.avgTrust != nil {
		avgTrust = *cur.avgTrust
	}
	avgRisk := 0.0
	if cur.avgRisk != nil {
		avgRisk = *cur.avgRisk
	}

	delta := 0.0
	if prevAvgTrust != nil {
		delta = avgTrust - *prevAvgTrust
	}

	verifiedPct := 0.0
	if cur.total > 0 {
		verifiedPct = float64(cur.verified) / float64(cur.total) * 100
	}

	riskDeltaPct := 0.0
	if prevRiskEvents > 0 {
		riskDeltaPct = float64(riskEvents-prevRiskEvents) / float64(prevRiskEvents) * 100
	} else if riskEvents > 0 {
		riskDeltaPct = 100
	}

	return &Summary{
		AvgTrust:           round1(avgTrust),
		ScoredSessions:     cur.scored,
		AvgTrustDelta:      round1(delta),
		AvgRisk:            round1(avgRisk),
		VerifiedUsers:      cur.verified,
		VerifiedPct:        round1(verifiedPct),
		RiskEvents:         riskEvents,
		RiskEventsDeltaPct: round1(riskDeltaPct),
		HighRiskSessions:   cur.highRisk,
		TotalSessions:      cur.total,
		CompletedSessions:  cur.completed,
	}, nil
}

func (s *QueryService) trend(ctx context.Context, orgID, projectID string, start time.Time, days int) ([]TrendPoint, error) {
	rows, err := s.db.Query(ctx, `
		SELECT date_trunc('day', created_at AT TIME ZONE 'UTC')::date AS day,
		       COUNT(*)::bigint,
		       COALESCE(AVG(trust_score), 0),
		       COALESCE(AVG(risk_score), 0)
		FROM sessions
		WHERE organization_id = $1 AND created_at >= $2
		  AND ($3 = '' OR project_id = $3)
		GROUP BY 1
		ORDER BY 1`,
		orgID, start, projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("trend: %w", err)
	}
	defer rows.Close()

	byDay := map[string]TrendPoint{}
	for rows.Next() {
		var day time.Time
		var sessions int64
		var avgTrust, avgRisk float64
		if err := rows.Scan(&day, &sessions, &avgTrust, &avgRisk); err != nil {
			return nil, err
		}
		key := day.Format("2006-01-02")
		byDay[key] = TrendPoint{
			Date:     key,
			Label:    day.Format("Jan 2"),
			AvgTrust: round1(avgTrust),
			AvgRisk:  round1(avgRisk),
			Sessions: sessions,
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Fill every day in the window so charts stay continuous
	out := make([]TrendPoint, 0, days)
	for i := days - 1; i >= 0; i-- {
		d := time.Now().UTC().AddDate(0, 0, -i).Truncate(24 * time.Hour)
		key := d.Format("2006-01-02")
		if p, ok := byDay[key]; ok {
			out = append(out, p)
			continue
		}
		out = append(out, TrendPoint{
			Date:  key,
			Label: d.Format("Jan 2"),
		})
	}
	return out, nil
}

func (s *QueryService) modules(ctx context.Context, orgID, projectID string, start time.Time) ([]ModuleStat, error) {
	rows, err := s.db.Query(ctx, `
		SELECT LOWER(m) AS module,
		       COUNT(*)::bigint AS total,
		       COUNT(*) FILTER (WHERE s.risk_score IS NOT NULL AND s.risk_score >= 70)::bigint AS flagged
		FROM sessions s
		CROSS JOIN LATERAL unnest(s.modules) AS m
		WHERE s.organization_id = $1 AND s.created_at >= $2
		  AND ($3 = '' OR s.project_id = $3)
		GROUP BY 1
		ORDER BY flagged DESC, total DESC
		LIMIT 12`,
		orgID, start, projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("modules: %w", err)
	}
	defer rows.Close()

	var out []ModuleStat
	for rows.Next() {
		var m ModuleStat
		if err := rows.Scan(&m.Module, &m.Total, &m.Flagged); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	if out == nil {
		out = []ModuleStat{}
	}
	return out, rows.Err()
}

func (s *QueryService) recommendations(ctx context.Context, orgID, projectID string, start time.Time) ([]RecommendationStat, error) {
	rows, err := s.db.Query(ctx, `
		SELECT COALESCE(NULLIF(metadata->>'recommendation', ''), 'unevaluated') AS recommendation,
		       COUNT(*)::bigint
		FROM sessions
		WHERE organization_id = $1 AND created_at >= $2
		  AND ($3 = '' OR project_id = $3)
		GROUP BY 1
		ORDER BY 2 DESC`,
		orgID, start, projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("recommendations: %w", err)
	}
	defer rows.Close()

	var out []RecommendationStat
	for rows.Next() {
		var r RecommendationStat
		if err := rows.Scan(&r.Recommendation, &r.Count); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	if out == nil {
		out = []RecommendationStat{}
	}
	return out, rows.Err()
}

func (s *QueryService) topSignals(ctx context.Context, orgID, projectID string, start time.Time) ([]SignalStat, error) {
	rows, err := s.db.Query(ctx, `
		SELECT e.type, COUNT(*)::bigint
		FROM events e
		JOIN sessions s ON s.id = e.session_id
		WHERE s.organization_id = $1 AND e.created_at >= $2
		  AND ($3 = '' OR s.project_id = $3)
		GROUP BY e.type
		ORDER BY COUNT(*) DESC
		LIMIT 10`,
		orgID, start, projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("signals: %w", err)
	}
	defer rows.Close()

	var out []SignalStat
	for rows.Next() {
		var sig SignalStat
		if err := rows.Scan(&sig.Name, &sig.Count); err != nil {
			return nil, err
		}
		out = append(out, sig)
	}
	if out == nil {
		out = []SignalStat{}
	}
	return out, rows.Err()
}

func round1(v float64) float64 {
	return float64(int(v*10+0.5)) / 10
}
