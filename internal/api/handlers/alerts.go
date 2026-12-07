package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/trustlayer/trustlayeros/internal/alerts"
	"github.com/trustlayer/trustlayeros/internal/api/middleware"
)

// AlertHandler handles alert management endpoints.
type AlertHandler struct {
	alertSvc *alerts.Service
}

func NewAlertHandler(alertSvc *alerts.Service) *AlertHandler {
	return &AlertHandler{alertSvc: alertSvc}
}

// List GET /v1/alerts
func (h *AlertHandler) List(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	status := c.Query("status")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	projectID, allowed := middleware.ResolveProjectScope(c, c.Query("project_id"))
	if !allowed {
		c.JSON(http.StatusForbidden, gin.H{"error": "project_key_mismatch"})
		return
	}
	list, err := h.alertSvc.List(c.Request.Context(), orgID, projectID, status, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "list_failed"})
		return
	}
	if list == nil {
		list = []*alerts.Alert{}
	}
	c.JSON(http.StatusOK, gin.H{"alerts": list, "count": len(list)})
}

// Resolve POST /v1/alerts/:id/resolve
func (h *AlertHandler) Resolve(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	alertID := c.Param("id")

	var req struct {
		ResolvedBy string `json:"resolved_by"`
		Notes      string `json:"notes"`
	}
	_ = c.ShouldBindJSON(&req)

	resolvedBy := req.ResolvedBy
	if resolvedBy == "" {
		resolvedBy = orgID
	}

	if err := h.alertSvc.Resolve(c.Request.Context(), orgID, alertID, resolvedBy, req.Notes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "resolve_failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"resolved": true, "id": alertID})
}
