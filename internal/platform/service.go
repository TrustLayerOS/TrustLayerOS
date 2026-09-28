package platform

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/trustlayer/trustlayeros/internal/events"
	"github.com/trustlayer/trustlayeros/internal/security"
)

// Service is the TrustLayer HQ data plane — cross-tenant, read-only.
type Service struct {
	db    *pgxpool.Pool
	audit *security.AuditLogger
}

func NewService(db *pgxpool.Pool, audit *security.AuditLogger) *Service {
	return &Service{db: db, audit: audit}
}

type NamedCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type DayPoint struct {
	Day      string `json:"day"`
	Sessions int    `json:"sessions"`
	Events   int    `json:"events"`
}

type Overview struct {
	Organizations int          `json:"organizations"`
	ConsoleUsers  int          `json:"console_users"`
	Sessions7d    int          `json:"sessions_7d"`
	Events7d      int          `json:"events_7d"`
	OpenAlerts    int          `json:"open_alerts"`
	SessionsTotal int          `json:"sessions_total"`
	AvgTrust      *float64     `json:"avg_trust,omitempty"`
	AvgRisk       *float64     `json:"avg_risk,omitempty"`
	ByStatus      []NamedCount `json:"by_status"`
	ByType        []NamedCount `json:"by_type"`
	Daily         []DayPoint   `json:"daily"`
}

type Tenant struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Plan         string    `json:"plan"`
	CreatedAt    time.Time `json:"created_at"`
	Members      int       `json:"members"`
	Sessions7d   int       `json:"sessions_7d"`
	Events7d     int       `json:"events_7d"`
	OpenAlerts   int       `json:"open_alerts"`
	AvgTrust     *float64  `json:"avg_trust,omitempty"`
	AvgRisk      *float64  `json:"avg_risk,omitempty"`
}

type TenantDetail struct {
	Tenant
	RecentSessions []SessionRow `json:"recent_sessions"`
	Team           []MemberRow  `json:"team"`
}

type MemberRow struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	JoinedAt  time.Time `json:"joined_at"`
}

type SessionRow struct {
	ID             string     `json:"id"`
	OrganizationID string     `json:"organization_id"`
	OrgName        string     `json:"org_name,omitempty"`
	UserID         string     `json:"user_id,omitempty"`
	Type           string     `json:"type"`
	Status         string     `json:"status"`
	TrustScore     *float64   `json:"trust_score,omitempty"`
	RiskScore      *float64   `json:"risk_score,omitempty"`
	Recommendation string     `json:"recommendation,omitempty"`
	TopReason      string     `json:"top_reason,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
}

type ConsoleUser struct {
	ID            string     `json:"id"`
	Email         string     `json:"email"`
	Name          string     `json:"name"`
	PlatformAdmin bool       `json:"platform_admin"`
	CreatedAt     time.Time  `json:"created_at"`
	LastLoginAt   *time.Time `json:"last_login_at,omitempty"`
	Orgs          int        `json:"orgs"`
}

type EndUser struct {
	UserID     string    `json:"user_id"`
	Sessions   int       `json:"sessions"`
	LastSeen   time.Time `json:"last_seen"`
	AvgTrust   *float64  `json:"avg_trust,omitempty"`
	AvgRisk    *float64  `json:"avg_risk,omitempty"`
}

type EventRow struct {
	ID             string         `json:"id"`
	SessionID      string         `json:"session_id"`
	OrganizationID string         `json:"organization_id"`
	OrgName        string         `json:"org_name,omitempty"`
	Type           string         `json:"type"`
	Summary        string         `json:"summary"`
	Data           map[string]any `json:"data"`
	Timestamp      time.Time      `json:"timestamp"`
}

func (s *Service) Overview(ctx context.Context) (*Overview, error) {
	o := &Overview{}
	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM organizations`).Scan(&o.Organizations)
	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&o.ConsoleUsers)
	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM sessions`).Scan(&o.SessionsTotal)
	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM sessions WHERE created_at > NOW() - INTERVAL '7 days'`).Scan(&o.Sessions7d)
	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM events WHERE created_at > NOW() - INTERVAL '7 days'`).Scan(&o.Events7d)
	_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM alerts WHERE status = 'open'`).Scan(&o.OpenAlerts)
	_ = s.db.QueryRow(ctx, `
		SELECT AVG(trust_score), AVG(risk_score)
		FROM sessions
		WHERE created_at > NOW() - INTERVAL '7 days'`).Scan(&o.AvgTrust, &o.AvgRisk)
	o.ByStatus = s.namedCounts(ctx, `
		SELECT status, COUNT(*) FROM sessions
		WHERE created_at > NOW() - INTERVAL '7 days'
		GROUP BY status ORDER BY COUNT(*) DESC`)
	o.ByType = s.namedCounts(ctx, `
		SELECT type, COUNT(*) FROM sessions
		WHERE created_at > NOW() - INTERVAL '7 days'
		GROUP BY type ORDER BY COUNT(*) DESC`)
	o.Daily = s.daily(ctx)
	if o.ByStatus == nil {
		o.ByStatus = []NamedCount{}
	}
	if o.ByType == nil {
		o.ByType = []NamedCount{}
	}
	if o.Daily == nil {
		o.Daily = []DayPoint{}
	}
	return o, nil
}

func (s *Service) namedCounts(ctx context.Context, q string) []NamedCount {
	rows, err := s.db.Query(ctx, q)
	if err != nil {
		return []NamedCount{}
	}
	defer rows.Close()
	var out []NamedCount
	for rows.Next() {
		var n NamedCount
		if err := rows.Scan(&n.Name, &n.Count); err != nil {
			continue
		}
		out = append(out, n)
	}
	return out
}

func (s *Service) daily(ctx context.Context) []DayPoint {
	rows, err := s.db.Query(ctx, `
		SELECT d.day::date::text,
		       COALESCE(s.n, 0),
		       COALESCE(e.n, 0)
		FROM generate_series(
		       (NOW() - INTERVAL '13 days')::date,
		       NOW()::date,
		       INTERVAL '1 day'
		     ) AS d(day)
		LEFT JOIN (
		  SELECT created_at::date AS day, COUNT(*) AS n
		  FROM sessions
		  WHERE created_at > NOW() - INTERVAL '14 days'
		  GROUP BY 1
		) s ON s.day = d.day
		LEFT JOIN (
		  SELECT created_at::date AS day, COUNT(*) AS n
		  FROM events
		  WHERE created_at > NOW() - INTERVAL '14 days'
		  GROUP BY 1
		) e ON e.day = d.day
		ORDER BY d.day`)
	if err != nil {
		return []DayPoint{}
	}
	defer rows.Close()
	var out []DayPoint
	for rows.Next() {
		var p DayPoint
		if err := rows.Scan(&p.Day, &p.Sessions, &p.Events); err != nil {
			continue
		}
		out = append(out, p)
	}
	return out
}

func (s *Service) ListTenants(ctx context.Context) ([]Tenant, error) {
	rows, err := s.db.Query(ctx, `
		SELECT o.id, o.name, o.plan, o.created_at,
		       (SELECT COUNT(*) FROM org_members m WHERE m.organization_id = o.id),
		       (SELECT COUNT(*) FROM sessions s WHERE s.organization_id = o.id AND s.created_at > NOW() - INTERVAL '7 days'),
		       (SELECT COUNT(*) FROM events e WHERE e.org_id = o.id AND e.created_at > NOW() - INTERVAL '7 days'),
		       (SELECT COUNT(*) FROM alerts a WHERE a.organization_id = o.id AND a.status = 'open'),
		       (SELECT AVG(trust_score) FROM sessions s WHERE s.organization_id = o.id AND s.trust_score IS NOT NULL),
		       (SELECT AVG(risk_score) FROM sessions s WHERE s.organization_id = o.id AND s.risk_score IS NOT NULL)
		FROM organizations o
		ORDER BY o.created_at DESC
		LIMIT 500`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Tenant
	for rows.Next() {
		var t Tenant
		if err := rows.Scan(
			&t.ID, &t.Name, &t.Plan, &t.CreatedAt,
			&t.Members, &t.Sessions7d, &t.Events7d, &t.OpenAlerts,
			&t.AvgTrust, &t.AvgRisk,
		); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	if out == nil {
		out = []Tenant{}
	}
	return out, rows.Err()
}

func (s *Service) GetTenant(ctx context.Context, orgID string) (*TenantDetail, error) {
	tenants, err := s.ListTenants(ctx)
	if err != nil {
		return nil, err
	}
	var found *Tenant
	for i := range tenants {
		if tenants[i].ID == orgID {
			found = &tenants[i]
			break
		}
	}
	if found == nil {
		return nil, ErrNotFound
	}
	detail := &TenantDetail{Tenant: *found}
	detail.RecentSessions, _ = s.ListSessions(ctx, orgID, 20)
	detail.Team, _ = s.ListMembers(ctx, orgID)
	return detail, nil
}

// ErrNotFound is returned when a tenant id does not exist.
var ErrNotFound = errString("not_found")

type errString string

func (e errString) Error() string { return string(e) }

func (s *Service) ListMembers(ctx context.Context, orgID string) ([]MemberRow, error) {
	rows, err := s.db.Query(ctx, `
		SELECT m.id, m.user_id, u.email, u.name, m.role, m.joined_at
		FROM org_members m
		JOIN users u ON u.id = m.user_id
		WHERE m.organization_id = $1
		ORDER BY m.joined_at ASC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MemberRow
	for rows.Next() {
		var m MemberRow
		if err := rows.Scan(&m.ID, &m.UserID, &m.Email, &m.Name, &m.Role, &m.JoinedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	if out == nil {
		out = []MemberRow{}
	}
	return out, rows.Err()
}

func (s *Service) ListSessions(ctx context.Context, orgID string, limit int) ([]SessionRow, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	q := `
		SELECT s.id, s.organization_id, o.name, COALESCE(s.user_id, ''), s.type, s.status,
		       s.trust_score, s.risk_score,
		       COALESCE(s.metadata->>'recommendation', ''), COALESCE(s.metadata->>'top_reason', ''),
		       s.created_at, s.completed_at
		FROM sessions s
		JOIN organizations o ON o.id = s.organization_id`
	args := []any{}
	if orgID != "" {
		q += ` WHERE s.organization_id = $1`
		args = append(args, orgID)
		q += ` ORDER BY s.created_at DESC LIMIT $2`
		args = append(args, limit)
	} else {
		q += ` ORDER BY s.created_at DESC LIMIT $1`
		args = append(args, limit)
	}
	rows, err := s.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SessionRow
	for rows.Next() {
		var r SessionRow
		var userID string
		if err := rows.Scan(
			&r.ID, &r.OrganizationID, &r.OrgName, &userID, &r.Type, &r.Status,
			&r.TrustScore, &r.RiskScore, &r.Recommendation, &r.TopReason,
			&r.CreatedAt, &r.CompletedAt,
		); err != nil {
			return nil, err
		}
		r.UserID = userID
		out = append(out, r)
	}
	if out == nil {
		out = []SessionRow{}
	}
	return out, rows.Err()
}

func (s *Service) ListConsoleUsers(ctx context.Context) ([]ConsoleUser, error) {
	rows, err := s.db.Query(ctx, `
		SELECT u.id, u.email, u.name, COALESCE(u.platform_admin, false), u.created_at, u.last_login_at,
		       (SELECT COUNT(*) FROM org_members m WHERE m.user_id = u.id)
		FROM users u
		ORDER BY u.created_at DESC
		LIMIT 500`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ConsoleUser
	for rows.Next() {
		var u ConsoleUser
		if err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.PlatformAdmin, &u.CreatedAt, &u.LastLoginAt, &u.Orgs); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	if out == nil {
		out = []ConsoleUser{}
	}
	return out, rows.Err()
}

func (s *Service) ListEndUsers(ctx context.Context, orgID string) ([]EndUser, error) {
	rows, err := s.db.Query(ctx, `
		SELECT COALESCE(user_id, ''), COUNT(*), MAX(created_at),
		       AVG(trust_score), AVG(risk_score)
		FROM sessions
		WHERE organization_id = $1 AND COALESCE(user_id, '') <> ''
		GROUP BY user_id
		ORDER BY MAX(created_at) DESC
		LIMIT 200`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EndUser
	for rows.Next() {
		var u EndUser
		if err := rows.Scan(&u.UserID, &u.Sessions, &u.LastSeen, &u.AvgTrust, &u.AvgRisk); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	if out == nil {
		out = []EndUser{}
	}
	return out, rows.Err()
}

func (s *Service) GetSession(ctx context.Context, id string) (*SessionRow, error) {
	var r SessionRow
	var userID string
	err := s.db.QueryRow(ctx, `
		SELECT s.id, s.organization_id, COALESCE(o.name, ''), COALESCE(s.user_id, ''), s.type, s.status,
		       s.trust_score, s.risk_score,
		       COALESCE(s.metadata->>'recommendation', ''), COALESCE(s.metadata->>'top_reason', ''),
		       s.created_at, s.completed_at
		FROM sessions s
		LEFT JOIN organizations o ON o.id = s.organization_id
		WHERE s.id = $1`, id,
	).Scan(
		&r.ID, &r.OrganizationID, &r.OrgName, &userID, &r.Type, &r.Status,
		&r.TrustScore, &r.RiskScore, &r.Recommendation, &r.TopReason,
		&r.CreatedAt, &r.CompletedAt,
	)
	if err != nil {
		return nil, err
	}
	r.UserID = userID
	return &r, nil
}

func (s *Service) ListEvents(ctx context.Context, orgID, sessionID, typeFilter string, limit int) ([]EventRow, error) {
	if limit <= 0 || limit > 200 {
		limit = 80
	}
	q := `
		SELECT e.id, e.session_id, e.org_id, COALESCE(o.name, ''), e.type, e.data, e.timestamp
		FROM events e
		LEFT JOIN organizations o ON o.id = e.org_id
		WHERE 1=1`
	args := []any{}
	n := 1
	if orgID != "" {
		q += ` AND e.org_id = $` + strconv.Itoa(n)
		args = append(args, orgID)
		n++
	}
	if sessionID != "" {
		q += ` AND e.session_id = $` + strconv.Itoa(n)
		args = append(args, sessionID)
		n++
	}
	if types := splitCSV(typeFilter); len(types) > 0 {
		q += ` AND e.type = ANY($` + strconv.Itoa(n) + `)`
		args = append(args, types)
		n++
	}
	q += ` ORDER BY e.timestamp DESC LIMIT $` + strconv.Itoa(n)
	args = append(args, limit)

	rows, err := s.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EventRow
	for rows.Next() {
		var r EventRow
		var raw []byte
		if err := rows.Scan(&r.ID, &r.SessionID, &r.OrganizationID, &r.OrgName, &r.Type, &raw, &r.Timestamp); err != nil {
			return nil, err
		}
		var data map[string]any
		_ = json.Unmarshal(raw, &data)
		r.Data = redactEventData(data)
		r.Summary = events.Summarize(r.Type, toIfaceMap(r.Data))
		out = append(out, r)
	}
	if out == nil {
		out = []EventRow{}
	}
	return out, rows.Err()
}

func (s *Service) ListAudit(ctx context.Context, orgID string, limit int) ([]*security.AuditEntry, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	q := `
		SELECT id, COALESCE(organization_id, ''), actor_id, actor_type, action,
		       resource_type, resource_id, ip_address, user_agent, metadata, created_at
		FROM audit_logs`
	args := []any{}
	if orgID != "" {
		q += ` WHERE organization_id = $1 ORDER BY created_at DESC LIMIT $2`
		args = append(args, orgID, limit)
	} else {
		q += ` ORDER BY created_at DESC LIMIT $1`
		args = append(args, limit)
	}
	rows, err := s.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*security.AuditEntry
	for rows.Next() {
		e := &security.AuditEntry{}
		var metaJSON []byte
		if err := rows.Scan(
			&e.ID, &e.OrganizationID, &e.ActorID, &e.ActorType, &e.Action,
			&e.ResourceType, &e.ResourceID, &e.IPAddress, &e.UserAgent,
			&metaJSON, &e.CreatedAt,
		); err != nil {
			continue
		}
		if len(metaJSON) > 0 {
			_ = json.Unmarshal(metaJSON, &e.Metadata)
		}
		out = append(out, e)
	}
	if out == nil {
		out = []*security.AuditEntry{}
	}
	return out, nil
}

func splitCSV(raw string) []string {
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

func toIfaceMap(data map[string]any) map[string]interface{} {
	out := make(map[string]interface{}, len(data))
	for k, v := range data {
		out[k] = v
	}
	return out
}

func redactEventData(data map[string]any) map[string]any {
	if data == nil {
		return map[string]any{}
	}
	out := make(map[string]any, len(data))
	for k, v := range data {
		switch k {
		case "image_b64", "audio_b64", "audio_pcm":
			out[k] = "[redacted]"
		default:
			out[k] = v
		}
	}
	return out
}

