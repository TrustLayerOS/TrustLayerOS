package security

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

// AuditEntry represents a single auditable action.
type AuditEntry struct {
	ID             string                 `json:"id"`
	OrganizationID string                 `json:"organization_id"`
	ActorID        string                 `json:"actor_id"`
	ActorType      string                 `json:"actor_type"` // user | api_key | system
	Action         string                 `json:"action"`
	ResourceType   string                 `json:"resource_type,omitempty"`
	ResourceID     string                 `json:"resource_id,omitempty"`
	IPAddress      string                 `json:"ip_address,omitempty"`
	UserAgent      string                 `json:"user_agent,omitempty"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt      time.Time              `json:"created_at"`
}

// AuditLogger writes audit entries to PostgreSQL.
type AuditLogger struct {
	db     *pgxpool.Pool
	logger *zap.Logger
}

func NewAuditLogger(db *pgxpool.Pool, logger *zap.Logger) *AuditLogger {
	return &AuditLogger{db: db, logger: logger}
}

// Log records an audit event. It is intentionally non-blocking — failures are
// logged but never returned to the caller so audit logging never breaks requests.
func (a *AuditLogger) Log(ctx context.Context, entry AuditEntry) {
	if entry.ID == "" {
		entry.ID = "audit_" + uuid.New().String()
	}
	entry.CreatedAt = time.Now().UTC()

	metaJSON, _ := json.Marshal(entry.Metadata)

	var orgID any
	if entry.OrganizationID != "" {
		orgID = entry.OrganizationID
	}

	_, err := a.db.Exec(ctx, `
		INSERT INTO audit_logs (
			id, organization_id, actor_id, actor_type, action,
			resource_type, resource_id, ip_address, user_agent, metadata, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		entry.ID, orgID, entry.ActorID, entry.ActorType, entry.Action,
		entry.ResourceType, entry.ResourceID, entry.IPAddress, entry.UserAgent,
		metaJSON, entry.CreatedAt,
	)
	if err != nil {
		a.logger.Error("failed to write audit log",
			zap.String("action", entry.Action),
			zap.Error(err),
		)
	}
}

// QueryLogs returns paginated audit logs for an organization.
func (a *AuditLogger) QueryLogs(ctx context.Context, orgID string, limit, offset int) ([]*AuditEntry, error) {
	if limit == 0 || limit > 500 {
		limit = 100
	}

	rows, err := a.db.Query(ctx, `
		SELECT id, organization_id, actor_id, actor_type, action,
		       resource_type, resource_id, ip_address, user_agent, metadata, created_at
		FROM audit_logs
		WHERE organization_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`,
		orgID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []*AuditEntry
	for rows.Next() {
		e := &AuditEntry{}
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
		entries = append(entries, e)
	}
	return entries, nil
}
