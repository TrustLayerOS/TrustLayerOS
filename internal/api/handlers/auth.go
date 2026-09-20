package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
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
	if projectID == "" {
		// Create a default project if none specified
		projectID = "proj_" + uuid.New().String()
		_, err := h.db.Exec(c.Request.Context(),
			"INSERT INTO projects (id, organization_id, name, created_at) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING",
			projectID, orgID, req.Name, time.Now().UTC(),
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "project_creation_failed", "message": err.Error()})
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
		"public_key":  publicKey,
		"secret_key":  secretKey,
		"project_id":  projectID,
		"name":        req.Name,
		"warning":     "Store the secret_key securely. It will not be shown again.",
		"created_at":  time.Now().UTC().Format(time.RFC3339),
	})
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
