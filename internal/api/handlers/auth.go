package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/trustlayer/trustlayeros/internal/api/middleware"
	"github.com/trustlayer/trustlayeros/internal/auth"
	"github.com/trustlayer/trustlayeros/internal/security"
)

// AuthHandler handles API key management and token issuance.
type AuthHandler struct {
	apiKeySvc *auth.APIKeyService
	jwtSvc    *auth.JWTService
	db        *pgxpool.Pool
	audit     *security.AuditLogger
}

func NewAuthHandler(apiKeySvc *auth.APIKeyService, jwtSvc *auth.JWTService, db *pgxpool.Pool) *AuthHandler {
	return &AuthHandler{apiKeySvc: apiKeySvc, jwtSvc: jwtSvc, db: db}
}

// WithAudit enables audit logging for key create / rotate.
func (h *AuthHandler) WithAudit(audit *security.AuditLogger) *AuthHandler {
	h.audit = audit
	return h
}

func (h *AuthHandler) auditKey(c *gin.Context, action, projectID, name string) {
	if h.audit == nil {
		return
	}
	actor := middleware.GetUserID(c)
	actorType := "user"
	if actor == "" {
		actor = middleware.GetOrgID(c)
		actorType = "api_key"
	}
	h.audit.Log(c.Request.Context(), security.AuditEntry{
		OrganizationID: middleware.GetOrgID(c),
		ActorID:        actor,
		ActorType:      actorType,
		Action:         action,
		ResourceType:   "api_key",
		ResourceID:     projectID,
		IPAddress:      c.ClientIP(),
		UserAgent:      c.GetHeader("User-Agent"),
		Metadata:       map[string]interface{}{"name": name},
	})
}

// GenerateKeys POST /v1/auth/keys
// Generates a public + secret key pair for a project.
// Requires an existing secret key (or JWT) to authenticate the caller.
func (h *AuthHandler) GenerateKeys(c *gin.Context) {
	orgID := middleware.GetOrgID(c)

	var req struct {
		ProjectID string `json:"project_id"`
		Name      string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}

	projectID := req.ProjectID
	if projectID != "" {
		var exists bool
		err := h.db.QueryRow(c.Request.Context(),
			`SELECT EXISTS(SELECT 1 FROM projects WHERE id = $1 AND organization_id = $2 AND archived_at IS NULL)`,
			projectID, orgID,
		).Scan(&exists)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "project_lookup_failed", "message": err.Error()})
			return
		}
		if !exists {
			c.JSON(http.StatusNotFound, gin.H{"error": "project_not_found"})
			return
		}
	} else {
		err := h.db.QueryRow(c.Request.Context(),
			`SELECT id FROM projects WHERE organization_id = $1 AND archived_at IS NULL ORDER BY created_at ASC LIMIT 1`,
			orgID,
		).Scan(&projectID)
		if err == pgx.ErrNoRows {
			projectID = "proj_" + uuid.NewString()
			_, err = h.db.Exec(c.Request.Context(),
				`INSERT INTO projects (id, organization_id, name, created_at) VALUES ($1, $2, 'Default Project', $3)`,
				projectID, orgID, time.Now().UTC(),
			)
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "project_lookup_failed", "message": err.Error()})
			return
		}
	}

	publicKey, secretKey, err := h.apiKeySvc.GenerateKeyPair(
		c.Request.Context(), orgID, projectID, req.Name,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "key_generation_failed", "message": err.Error()})
		return
	}

	h.auditKey(c, "api_key.created", projectID, req.Name)

	c.JSON(http.StatusCreated, gin.H{
		"public_key": publicKey,
		"secret_key": secretKey,
		"project_id": projectID,
		"name":       req.Name,
		"warning":    "Store the secret_key securely. It will not be shown again.",
		"created_at": time.Now().UTC().Format(time.RFC3339),
	})
}

// ListKeys GET /v1/auth/keys
// Returns safe key metadata; secret key material is never stored in recoverable form.
func (h *AuthHandler) ListKeys(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	projectID := c.Query("project_id")
	if projectID != "" {
		var exists bool
		if err := h.db.QueryRow(c.Request.Context(),
			`SELECT EXISTS(SELECT 1 FROM projects WHERE id = $1 AND organization_id = $2)`,
			projectID, orgID,
		).Scan(&exists); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "project_lookup_failed", "message": err.Error()})
			return
		}
		if !exists {
			c.JSON(http.StatusNotFound, gin.H{"error": "project_not_found"})
			return
		}
	}

	rows, err := h.db.Query(c.Request.Context(), `
		SELECT id, project_id, name, key_prefix, key_type, created_at, last_used_at, revoked_at
		FROM api_keys
		WHERE organization_id = $1 AND ($2 = '' OR project_id = $2)
		ORDER BY created_at DESC`,
		orgID, projectID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "api_keys_failed", "message": err.Error()})
		return
	}
	defer rows.Close()

	type apiKeyRow struct {
		ID         string     `json:"id"`
		ProjectID  *string    `json:"project_id,omitempty"`
		Name       string     `json:"name"`
		KeyPrefix  string     `json:"key_prefix"`
		KeyType    string     `json:"key_type"`
		CreatedAt  time.Time  `json:"created_at"`
		LastUsedAt *time.Time `json:"last_used_at,omitempty"`
		RevokedAt  *time.Time `json:"revoked_at,omitempty"`
	}

	keys := make([]apiKeyRow, 0)
	for rows.Next() {
		var key apiKeyRow
		var projectID sql.NullString
		var lastUsedAt, revokedAt sql.NullTime
		if err := rows.Scan(
			&key.ID, &projectID, &key.Name, &key.KeyPrefix, &key.KeyType,
			&key.CreatedAt, &lastUsedAt, &revokedAt,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "api_keys_failed", "message": err.Error()})
			return
		}
		if projectID.Valid {
			key.ProjectID = &projectID.String
		}
		if lastUsedAt.Valid {
			key.LastUsedAt = &lastUsedAt.Time
		}
		if revokedAt.Valid {
			key.RevokedAt = &revokedAt.Time
		}
		keys = append(keys, key)
	}
	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "api_keys_failed", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"keys": keys, "count": len(keys)})
}

func (h *AuthHandler) RevokeKey(c *gin.Context) {
	var projectID, name string
	err := h.db.QueryRow(c.Request.Context(), `
		UPDATE api_keys SET revoked_at = NOW()
		WHERE id = $1 AND organization_id = $2 AND revoked_at IS NULL
		RETURNING COALESCE(project_id, ''), name`,
		c.Param("id"), middleware.GetOrgID(c),
	).Scan(&projectID, &name)
	if err == pgx.ErrNoRows {
		var exists bool
		if lookupErr := h.db.QueryRow(c.Request.Context(),
			`SELECT EXISTS(SELECT 1 FROM api_keys WHERE id = $1 AND organization_id = $2)`,
			c.Param("id"), middleware.GetOrgID(c),
		).Scan(&exists); lookupErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "key_lookup_failed", "message": lookupErr.Error()})
			return
		}
		if !exists {
			c.JSON(http.StatusNotFound, gin.H{"error": "api_key_not_found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"revoked": true, "id": c.Param("id")})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "key_revocation_failed", "message": err.Error()})
		return
	}
	h.auditKey(c, "api_key.revoked", projectID, name)
	c.JSON(http.StatusOK, gin.H{"revoked": true, "id": c.Param("id")})
}

// IssueToken POST /v1/auth/token
// Issues a short-lived JWT for a user or service account.
// Requires a valid secret API key.
func (h *AuthHandler) IssueToken(c *gin.Context) {
	orgID := middleware.GetOrgID(c)

	var req struct {
		UserID string `json:"user_id" binding:"required"`
		Role   string `json:"role"`
		TTLMin int    `json:"ttl_minutes"` // 0 → default 60 min
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}

	role := req.Role
	if role == "" {
		role = "developer"
	}
	ttl := time.Duration(req.TTLMin) * time.Minute
	if ttl == 0 {
		ttl = 60 * time.Minute
	}
	if ttl > 24*time.Hour {
		ttl = 24 * time.Hour
	}

	token, err := h.jwtSvc.Generate(req.UserID, orgID, role, ttl)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token_generation_failed", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":      token,
		"token_type": "Bearer",
		"expires_in": int(ttl.Seconds()),
		"user_id":    req.UserID,
		"org_id":     orgID,
	})
}

// RotateKeys POST /v1/auth/keys/rotate
// Revokes the current key and issues a fresh pair.
func (h *AuthHandler) RotateKeys(c *gin.Context) {
	orgID := middleware.GetOrgID(c)

	var req struct {
		KeyPrefix string `json:"key_prefix" binding:"required"`
		Name      string `json:"name" binding:"required"`
		ProjectID string `json:"project_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}

	// Revoke existing keys matching the prefix for this org
	_, err := h.db.Exec(c.Request.Context(), `
		UPDATE api_keys
		SET revoked_at = $1
		WHERE organization_id = $2 AND key_prefix = $3 AND revoked_at IS NULL`,
		time.Now().UTC(), orgID, req.KeyPrefix,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "revocation_failed", "message": err.Error()})
		return
	}

	projectID := req.ProjectID
	if projectID == "" {
		projectID = "proj_" + uuid.New().String()
	}

	publicKey, secretKey, err := h.apiKeySvc.GenerateKeyPair(
		c.Request.Context(), orgID, projectID, req.Name,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "key_generation_failed", "message": err.Error()})
		return
	}

	h.auditKey(c, "api_key.rotated", projectID, req.Name)

	c.JSON(http.StatusOK, gin.H{
		"public_key": publicKey,
		"secret_key": secretKey,
		"rotated":    true,
		"warning":    "Previous keys have been revoked. Store the new secret_key securely.",
	})
}
