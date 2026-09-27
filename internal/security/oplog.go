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
		INSERT INTO operational_logs (id, organization_id, method, route, status, reason, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		entry.ID, entry.OrganizationID, entry.Method, entry.Route, entry.Status, entry.Reason, entry.CreatedAt,
	)
	if err != nil && o.logger != nil {
		o.logger.Error("failed to write operational log", zap.Error(err))
	}
}

// List returns recent operational logs for one org, newest first.
func (o *OpLogger) List(ctx context.Context, orgID string, limit, offset int) ([]*OpEntry, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := o.db.Query(ctx, `
		SELECT id, organization_id, method, route, status, reason, created_at
		FROM operational_logs
		WHERE organization_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`,
		orgID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*OpEntry
	for rows.Next() {
		e := &OpEntry{}
		if err := rows.Scan(&e.ID, &e.OrganizationID, &e.Method, &e.Route, &e.Status, &e.Reason, &e.CreatedAt); err != nil {
			continue
		}
		out = append(out, e)
	}
	return out, rows.Err()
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
