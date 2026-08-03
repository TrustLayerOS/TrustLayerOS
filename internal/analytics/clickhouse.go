// Package analytics writes trust events and scores to ClickHouse
// for real-time analytics and dashboard queries.
package analytics

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"
)

// Writer sends analytics data to ClickHouse via HTTP interface.
type Writer struct {
	baseURL    string
	httpClient *http.Client
	logger     *zap.Logger
	database   string
}

func NewWriter(clickhouseURL string, logger *zap.Logger) *Writer {
	return &Writer{
		baseURL:  strings.TrimRight(clickhouseURL, "/"),
		database: "trustlayer_analytics",
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		logger: logger,
	}
}

// WriteEvent inserts a single trust event into ClickHouse.
func (w *Writer) WriteEvent(ctx context.Context, e EventRow) {
	query := fmt.Sprintf(`INSERT INTO %s.events (id, session_id, org_id, type, data, processed, timestamp, created_at) VALUES ('%s','%s','%s','%s','%s',%d,'%s','%s')`,
		w.database,
		escape(e.ID), escape(e.SessionID), escape(e.OrgID),
		escape(e.Type), escape(e.Data),
		boolToInt(e.Processed),
		e.Timestamp.UTC().Format("2006-01-02 15:04:05.999"),
		e.CreatedAt.UTC().Format("2006-01-02 15:04:05.999"),
	)
	w.exec(ctx, query)
}

// WriteTrustHistory records a trust/risk snapshot for a session.
func (w *Writer) WriteTrustHistory(ctx context.Context, h TrustHistoryRow) {
	query := fmt.Sprintf(`INSERT INTO %s.trust_history (id, session_id, org_id, user_id, trust_score, risk_score, session_type, created_at) VALUES ('%s','%s','%s','%s',%.2f,%.2f,'%s','%s')`,
		w.database,
		escape(h.ID), escape(h.SessionID), escape(h.OrgID), escape(h.UserID),
		h.TrustScore, h.RiskScore, escape(h.SessionType),
		h.CreatedAt.UTC().Format("2006-01-02 15:04:05.999"),
	)
	w.exec(ctx, query)
}

// WriteSession records a completed session for dashboard analytics.
func (w *Writer) WriteSession(ctx context.Context, s SessionRow) {
	var completedStr string
	if s.CompletedAt != nil {
		completedStr = fmt.Sprintf("'%s'", s.CompletedAt.UTC().Format("2006-01-02 15:04:05.999"))
	} else {
		completedStr = "NULL"
	}

	var trustStr, riskStr string
	if s.TrustScore != nil {
		trustStr = fmt.Sprintf("%.2f", *s.TrustScore)
	} else {
		trustStr = "NULL"
	}
	if s.RiskScore != nil {
		riskStr = fmt.Sprintf("%.2f", *s.RiskScore)
	} else {
		riskStr = "NULL"
	}

	query := fmt.Sprintf(`INSERT INTO %s.sessions (id, org_id, user_id, type, status, trust_score, risk_score, event_count, created_at, completed_at) VALUES ('%s','%s','%s','%s','%s',%s,%s,%d,'%s',%s)`,
		w.database,
		escape(s.ID), escape(s.OrgID), escape(s.UserID),
		escape(s.Type), escape(s.Status),
		trustStr, riskStr, s.EventCount,
		s.CreatedAt.UTC().Format("2006-01-02 15:04:05.999"),
		completedStr,
	)
	w.exec(ctx, query)
}

func (w *Writer) exec(ctx context.Context, query string) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		w.baseURL+"/?database="+w.database,
		strings.NewReader(query),
	)
	if err != nil {
		w.logger.Error("building ClickHouse request", zap.Error(err))
		return
	}
	req.Header.Set("Content-Type", "text/plain")

	resp, err := w.httpClient.Do(req)
	if err != nil {
		w.logger.Warn("ClickHouse write failed", zap.Error(err))
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		w.logger.Warn("ClickHouse returned non-200", zap.Int("status", resp.StatusCode))
	}
}

// ─── Row types ────────────────────────────────────────────────────────────────

type EventRow struct {
	ID        string
	SessionID string
	OrgID     string
	Type      string
	Data      string // JSON
	Processed bool
	Timestamp time.Time
	CreatedAt time.Time
}

type TrustHistoryRow struct {
	ID          string
	SessionID   string
	OrgID       string
	UserID      string
	TrustScore  float64
	RiskScore   float64
	SessionType string
	CreatedAt   time.Time
}

type SessionRow struct {
	ID          string
	OrgID       string
	UserID      string
	Type        string
	Status      string
	TrustScore  *float64
	RiskScore   *float64
	EventCount  int
	CreatedAt   time.Time
	CompletedAt *time.Time
}

func escape(s string) string {
	return strings.ReplaceAll(s, "'", "\\'")
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
