package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/trustlayer/trustlayeros/internal/api/middleware"
	"github.com/trustlayer/trustlayeros/internal/mlclient"
	"github.com/trustlayer/trustlayeros/internal/platform"
	"github.com/trustlayer/trustlayeros/internal/security"
)

// PlatformHandler is TrustLayer HQ — all-tenant read APIs.
type PlatformHandler struct {
	svc   *platform.Service
	audit *security.AuditLogger
	ml    *mlclient.Client
}

func NewPlatformHandler(svc *platform.Service, audit *security.AuditLogger) *PlatformHandler {
	return &PlatformHandler{svc: svc, audit: audit}
}

func (h *PlatformHandler) WithML(ml *mlclient.Client) *PlatformHandler {
	h.ml = ml
	return h
}

func (h *PlatformHandler) MLRuntime(c *gin.Context) {
	if h.ml == nil {
		c.JSON(http.StatusOK, mlclient.RuntimeReport{ML: "down", Status: "down", Voice: "degraded"})
		return
	}
	c.JSON(http.StatusOK, h.ml.Ready(c.Request.Context()))
}

func (h *PlatformHandler) Overview(c *gin.Context) {
	out, err := h.svc.Overview(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "overview_failed", "message": err.Error()})
		return
	}
	h.note(c, "platform.overview", "", "")
	c.JSON(http.StatusOK, out)
}

func (h *PlatformHandler) ListTenants(c *gin.Context) {
	rows, err := h.svc.ListTenants(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "list_failed", "message": err.Error()})
		return
	}
	h.note(c, "platform.tenants.list", "", "")
	c.JSON(http.StatusOK, gin.H{"tenants": rows, "count": len(rows)})
}

func (h *PlatformHandler) GetTenant(c *gin.Context) {
	id := c.Param("id")
	row, err := h.svc.GetTenant(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, platform.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "not_found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "fetch_failed", "message": err.Error()})
		return
	}
	h.note(c, "platform.tenant.view", "organization", id)
	c.JSON(http.StatusOK, row)
}

func (h *PlatformHandler) ListMembers(c *gin.Context) {
	orgID := c.Param("id")
	rows, err := h.svc.ListMembers(c.Request.Context(), orgID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "list_failed", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"members": rows, "count": len(rows)})
}

func (h *PlatformHandler) ListEndUsers(c *gin.Context) {
	orgID := c.Param("id")
	rows, err := h.svc.ListEndUsers(c.Request.Context(), orgID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "list_failed", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"users": rows, "count": len(rows)})
}

func (h *PlatformHandler) ListSessions(c *gin.Context) {
	orgID := c.Query("org_id")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	rows, err := h.svc.ListSessions(c.Request.Context(), orgID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "list_failed", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"sessions": rows, "count": len(rows)})
}

func (h *PlatformHandler) GetSession(c *gin.Context) {
	row, err := h.svc.GetSession(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "session_not_found"})
		return
	}
	c.JSON(http.StatusOK, row)
}

func (h *PlatformHandler) ListEvents(c *gin.Context) {
	rows, err := h.svc.ListEvents(
		c.Request.Context(),
		c.Query("org_id"),
		c.Query("session_id"),
		c.Query("type"),
		atoi(c.DefaultQuery("limit", "80")),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "list_failed", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"events": rows, "count": len(rows)})
}

func (h *PlatformHandler) ListUsers(c *gin.Context) {
	rows, err := h.svc.ListConsoleUsers(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "list_failed", "message": err.Error()})
		return
	}
	h.note(c, "platform.users.list", "", "")
	c.JSON(http.StatusOK, gin.H{"users": rows, "count": len(rows)})
}

func (h *PlatformHandler) ListLogs(c *gin.Context) {
	rows, err := h.svc.ListAudit(c.Request.Context(), c.Query("org_id"), atoi(c.DefaultQuery("limit", "100")))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "list_failed", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"logs": rows, "count": len(rows)})
}

func (h *PlatformHandler) note(c *gin.Context, action, resourceType, resourceID string) {
	if h.audit == nil {
		return
	}
	h.audit.Log(c.Request.Context(), security.AuditEntry{
		ActorID:      middleware.GetUserID(c),
		ActorType:    "platform_admin",
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		IPAddress:    c.ClientIP(),
	})
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
