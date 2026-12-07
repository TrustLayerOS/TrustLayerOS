package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/trustlayer/trustlayeros/internal/api/middleware"
	"github.com/trustlayer/trustlayeros/internal/domain"
)

// PolicyHandler manages custom policy CRUD.
type PolicyHandler struct {
	db *pgxpool.Pool
}

func NewPolicyHandler(db *pgxpool.Pool) *PolicyHandler {
	return &PolicyHandler{db: db}
}

// Create POST /v1/policies
func (h *PolicyHandler) Create(c *gin.Context) {
	orgID := middleware.GetOrgID(c)

	var req struct {
		Name           string                   `json:"name" binding:"required"`
		Conditions     []domain.PolicyCondition `json:"conditions" binding:"required"`
		ConditionLogic string                   `json:"condition_logic"`
		Action         string                   `json:"action" binding:"required"`
		Priority       int                      `json:"priority"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}

	condJSON, _ := json.Marshal(req.Conditions)
	logic := req.ConditionLogic
	if logic == "" {
		logic = "AND"
	}
	priority := req.Priority
	if priority == 0 {
		priority = 500
	}

	now := time.Now().UTC()
	pol := domain.Policy{
		ID:             "pol_" + uuid.New().String(),
		OrganizationID: orgID,
		Name:           req.Name,
		Conditions:     req.Conditions,
		ConditionLogic: logic,
		Action:         domain.PolicyAction(req.Action),
		Priority:       priority,
		Enabled:        true,
		Version:        1,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	_, err := h.db.Exec(c.Request.Context(), `
		INSERT INTO policies (id, organization_id, name, conditions, condition_logic, action, priority, enabled, version, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		pol.ID, pol.OrganizationID, pol.Name,
		condJSON, pol.ConditionLogic, string(pol.Action),
		pol.Priority, pol.Enabled, pol.Version,
		pol.CreatedAt, pol.UpdatedAt,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "create_failed", "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, pol)
}

// List GET /v1/policies
func (h *PolicyHandler) List(c *gin.Context) {
	orgID := middleware.GetOrgID(c)

	rows, err := h.db.Query(c.Request.Context(), `
		SELECT id, name, conditions, condition_logic, action, priority, enabled, version, created_at
		FROM policies WHERE organization_id = $1 ORDER BY priority ASC`, orgID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "list_failed"})
		return
	}
	defer rows.Close()

	var policies []domain.Policy
	for rows.Next() {
		var pol domain.Policy
		var condJSON []byte
		if err := rows.Scan(
			&pol.ID, &pol.Name, &condJSON, &pol.ConditionLogic,
			&pol.Action, &pol.Priority, &pol.Enabled, &pol.Version, &pol.CreatedAt,
		); err != nil {
			continue
		}
		_ = json.Unmarshal(condJSON, &pol.Conditions)
		policies = append(policies, pol)
	}

	if policies == nil {
		policies = []domain.Policy{}
	}
	c.JSON(http.StatusOK, gin.H{"policies": policies, "count": len(policies)})
}

// Delete DELETE /v1/policies/:id
func (h *PolicyHandler) Delete(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	policyID := c.Param("id")

	_, err := h.db.Exec(c.Request.Context(),
		"DELETE FROM policies WHERE id = $1 AND organization_id = $2",
		policyID, orgID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "delete_failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true, "id": policyID})
}

// Update PUT /v1/policies/:id
func (h *PolicyHandler) Update(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	policyID := c.Param("id")

	var req struct {
		Name           string                   `json:"name"`
		Conditions     []domain.PolicyCondition `json:"conditions"`
		ConditionLogic string                   `json:"condition_logic"`
		Action         string                   `json:"action"`
		Priority       int                      `json:"priority"`
		Enabled        *bool                    `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}

	now := time.Now().UTC()

	// Fetch current version
	var currentVersion int
	row := h.db.QueryRow(c.Request.Context(),
		"SELECT version FROM policies WHERE id = $1 AND organization_id = $2",
		policyID, orgID,
	)
	if err := row.Scan(&currentVersion); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "policy_not_found"})
		return
	}

	var condJSON interface{}
	if req.Conditions != nil {
		if len(req.Conditions) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": "conditions must not be empty"})
			return
		}
		encoded, err := json.Marshal(req.Conditions)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": "conditions could not be encoded"})
			return
		}
		condJSON = string(encoded)
	}

	var enabled interface{}
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	_, err := h.db.Exec(c.Request.Context(), `
		UPDATE policies
		SET name = COALESCE(NULLIF($1,''), name),
		    conditions = COALESCE($2::jsonb, conditions),
		    condition_logic = CASE WHEN $3 != '' THEN $3 ELSE condition_logic END,
		    action = CASE WHEN $4 != '' THEN $4 ELSE action END,
		    priority = CASE WHEN $5 > 0 THEN $5 ELSE priority END,
		    enabled = COALESCE($6, enabled),
		    version = $7,
		    updated_at = $8
		WHERE id = $9 AND organization_id = $10`,
		req.Name, condJSON, req.ConditionLogic, req.Action,
		req.Priority, enabled, currentVersion+1, now,
		policyID, orgID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "update_failed", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":         policyID,
		"version":    currentVersion + 1,
		"updated_at": now.Format(time.RFC3339),
		"updated":    true,
	})
}
