package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/trustlayer/trustlayeros/internal/api/middleware"
	"github.com/trustlayer/trustlayeros/internal/compliance"
	"github.com/trustlayer/trustlayeros/internal/security"
)

// ComplianceHandler handles GDPR, consent, retention, and audit log endpoints.
type ComplianceHandler struct {
	complianceSvc *compliance.Service
	auditLogger   *security.AuditLogger
}

func NewComplianceHandler(svc *compliance.Service, audit *security.AuditLogger) *ComplianceHandler {
	return &ComplianceHandler{complianceSvc: svc, auditLogger: audit}
}

// GrantConsent POST /v1/compliance/consent
func (h *ComplianceHandler) GrantConsent(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	var req struct {
		UserID      string `json:"user_id" binding:"required"`
		ConsentType string `json:"consent_type" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}

	err := h.complianceSvc.GrantConsent(
		c.Request.Context(), orgID, req.UserID, req.ConsentType,
		c.ClientIP(), c.GetHeader("User-Agent"),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "consent_failed"})
		return
	}

	h.auditLogger.Log(c.Request.Context(), security.AuditEntry{
		OrganizationID: orgID,
		ActorID:        firstNonEmpty(middleware.GetUserID(c), orgID),
		ActorType:      actorType(c),
		Action:         "consent.granted",
		ResourceType:   "user",
		ResourceID:     req.UserID,
		IPAddress:      c.ClientIP(),
	})

	c.JSON(http.StatusOK, gin.H{"granted": true, "user_id": req.UserID, "consent_type": req.ConsentType})
}

// ListConsents GET /v1/compliance/consent
func (h *ComplianceHandler) ListConsents(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	userID := c.Query("user_id")
	rows, err := h.complianceSvc.ListConsents(c.Request.Context(), orgID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "list_failed", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"consents": rows, "count": len(rows)})
}

// RevokeConsent DELETE /v1/compliance/consent
func (h *ComplianceHandler) RevokeConsent(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	var req struct {
		UserID      string `json:"user_id" binding:"required"`
		ConsentType string `json:"consent_type" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}

	if err := h.complianceSvc.RevokeConsent(c.Request.Context(), orgID, req.UserID, req.ConsentType); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "revoke_failed"})
		return
	}

	h.auditLogger.Log(c.Request.Context(), security.AuditEntry{
		OrganizationID: orgID,
		ActorID:        firstNonEmpty(middleware.GetUserID(c), orgID),
		ActorType:      actorType(c),
		Action:         "consent.revoked",
		ResourceType:   "user",
		ResourceID:     req.UserID,
		IPAddress:      c.ClientIP(),
		Metadata:       map[string]interface{}{"consent_type": req.ConsentType},
	})

	c.JSON(http.StatusOK, gin.H{"revoked": true})
}

// DeleteUserData DELETE /v1/compliance/users/:user_id
// GDPR right-to-erasure endpoint.
func (h *ComplianceHandler) DeleteUserData(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	userID := c.Param("user_id")

	if err := h.complianceSvc.DeleteUserData(c.Request.Context(), orgID, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "deletion_failed", "message": err.Error()})
		return
	}

	h.auditLogger.Log(c.Request.Context(), security.AuditEntry{
		OrganizationID: orgID,
		ActorID:        firstNonEmpty(middleware.GetUserID(c), orgID),
		ActorType:      actorType(c),
		Action:         "user_data.deleted",
		ResourceType:   "user",
		ResourceID:     userID,
		IPAddress:      c.ClientIP(),
	})

	c.JSON(http.StatusOK, gin.H{"deleted": true, "user_id": userID})
}

// ExportUserData GET /v1/compliance/users/:user_id/export
func (h *ComplianceHandler) ExportUserData(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	userID := c.Param("user_id")

	exp, err := h.complianceSvc.ExportUserData(c.Request.Context(), orgID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "export_failed", "message": err.Error()})
		return
	}

	h.auditLogger.Log(c.Request.Context(), security.AuditEntry{
		OrganizationID: orgID,
		ActorID:        firstNonEmpty(middleware.GetUserID(c), orgID),
		ActorType:      actorType(c),
		Action:         "user_data.exported",
		ResourceType:   "user",
		ResourceID:     userID,
		IPAddress:      c.ClientIP(),
	})

	c.JSON(http.StatusOK, exp)
}

// GetRetentionPolicy GET /v1/compliance/retention
func (h *ComplianceHandler) GetRetentionPolicy(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	pol, err := h.complianceSvc.GetRetentionPolicy(c.Request.Context(), orgID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "fetch_failed"})
		return
	}
	c.JSON(http.StatusOK, pol)
}

// UpdateRetentionPolicy PUT /v1/compliance/retention
func (h *ComplianceHandler) UpdateRetentionPolicy(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	var req compliance.RetentionPolicy
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request"})
		return
	}
	if err := h.complianceSvc.UpdateRetentionPolicy(c.Request.Context(), orgID, req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "update_failed"})
		return
	}
	c.JSON(http.StatusOK, req)
}

// GetAuditLogs GET /v1/compliance/audit
func (h *ComplianceHandler) GetAuditLogs(c *gin.Context) {
	orgID := middleware.GetOrgID(c)

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	logs, err := h.auditLogger.QueryLogs(c.Request.Context(), orgID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "query_failed"})
		return
	}
	if logs == nil {
		logs = []*security.AuditEntry{}
	}
	c.JSON(http.StatusOK, gin.H{"logs": logs, "count": len(logs)})
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func actorType(c *gin.Context) string {
	if middleware.GetUserID(c) != "" {
		return "user"
	}
	return "api_key"
}
