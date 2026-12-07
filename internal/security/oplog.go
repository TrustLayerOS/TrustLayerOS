package security

import (
	"context"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

// OpEntry is one API request the customer can read.
// It stores the route, status, and a short reason. Not the body.
type OpEntry struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organization_id"`
	ProjectID      string    `json:"project_id,omitempty"`
	Method         string    `json:"method"`
	Route          string    `json:"route"`
	Status         int       `json:"status"`
	Reason         string    `json:"reason"`
	CreatedAt      time.Time `json:"created_at"`
}

// OpLogger writes and reads operational_logs.
type OpLogger struct {
	db     *pgxpool.Pool
	logger *zap.Logger
}

func NewOpLogger(db *pgxpool.Pool, logger *zap.Logger) *OpLogger {
	return &OpLogger{db: db, logger: logger}
}

// Write records one request. A failure is logged and never returned.
func (o *OpLogger) Write(ctx context.Context, entry OpEntry) {
	if o == nil || o.db == nil || entry.OrganizationID == "" {
		return
	}
	if entry.ID == "" {
		entry.ID = "oplog_" + uuid.New().String()
	}
	entry.Method = strings.ToUpper(strings.TrimSpace(entry.Method))
	entry.Route = cleanRoute(entry.Route)
	entry.Reason = cleanReason(entry.Reason)
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now().UTC()
	}
	_, err := o.db.Exec(ctx, `
		INSERT INTO operational_logs (id, organization_id, project_id, method, route, status, reason, created_at)
		VALUES (
			$1, $2,
			CASE WHEN EXISTS (
				SELECT 1 FROM projects WHERE id = $3 AND organization_id = $2
			) THEN NULLIF($3, '') ELSE NULL END,
			$4, $5, $6, $7, $8
		)`,
		entry.ID, entry.OrganizationID, entry.ProjectID, entry.Method, entry.Route,
		entry.Status, entry.Reason, entry.CreatedAt,
	)
	if err != nil && o.logger != nil {
		o.logger.Error("failed to write operational log", zap.Error(err))
	}
}

// List returns recent operational logs for one org or project, newest first.
func (o *OpLogger) List(ctx context.Context, orgID, projectID string, limit, offset int) ([]*OpEntry, int, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	var total int
	if err := o.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM operational_logs
		WHERE organization_id = $1 AND ($2 = '' OR project_id = $2)`,
		orgID, projectID,
	).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := o.db.Query(ctx, `
		SELECT id, organization_id, COALESCE(project_id, ''), method, route, status, reason, created_at
		FROM operational_logs
		WHERE organization_id = $1 AND ($2 = '' OR project_id = $2)
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4`,
		orgID, projectID, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]*OpEntry, 0, limit)
	for rows.Next() {
		e := &OpEntry{}
		if err := rows.Scan(&e.ID, &e.OrganizationID, &e.ProjectID, &e.Method, &e.Route, &e.Status, &e.Reason, &e.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

// ReasonFor maps an HTTP status to a short label. It never echoes a body.
func ReasonFor(status int, fallback string) string {
	if status >= 200 && status < 400 {
		return "ok"
	}
	switch status {
	case http.StatusBadRequest:
		return "bad_request"
	case http.StatusUnauthorized:
		return "unauthorized"
	case http.StatusForbidden:
		return "forbidden"
	case http.StatusNotFound:
		return "not_found"
	case http.StatusConflict:
		return "conflict"
	case http.StatusTooManyRequests:
		return "rate_limited"
	case http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable:
		return "request_failed"
	}
	if fallback != "" && !looksSecret(fallback) {
		return cleanReason(fallback)
	}
	if status >= 400 {
		return "request_failed"
	}
	return "ok"
}

func cleanRoute(path string) string {
	path = strings.TrimSpace(path)
	if i := strings.IndexAny(path, "?#"); i >= 0 {
		path = path[:i]
	}
	path = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, path)
	if len(path) > 180 {
		path = path[:180]
	}
	if path == "" {
		return "/"
	}
	return path
}

func cleanReason(reason string) string {
	reason = strings.TrimSpace(reason)
	reason = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, reason)
	if looksSecret(reason) {
		return "request_failed"
	}
	if len(reason) > 80 {
		reason = reason[:80]
	}
	return reason
}

func looksSecret(s string) bool {
	lower := strings.ToLower(s)
	for _, word := range []string{"bearer ", "password", "secret", "api_key", "token=", "authorization"} {
		if strings.Contains(lower, word) {
			return true
		}
	}
	return false
}
