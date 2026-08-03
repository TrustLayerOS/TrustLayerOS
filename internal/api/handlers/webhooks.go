package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/trustlayer/trustlayeros/internal/api/middleware"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/webhook"
)

// WebhookHandler manages webhook endpoint CRUD.
type WebhookHandler struct {
	webhookSvc *webhook.Service
}

func NewWebhookHandler(webhookSvc *webhook.Service) *WebhookHandler {
	return &WebhookHandler{webhookSvc: webhookSvc}
}

// Register POST /v1/webhooks
func (h *WebhookHandler) Register(c *gin.Context) {
	orgID := middleware.GetOrgID(c)

	var req struct {
		URL    string   `json:"url" binding:"required,url"`
		Events []string `json:"events"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}

	endpoint, err := h.webhookSvc.Register(c.Request.Context(), orgID, req.URL, req.Events)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "registration_failed", "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, endpoint)
}

// List GET /v1/webhooks
func (h *WebhookHandler) List(c *gin.Context) {
	orgID := middleware.GetOrgID(c)

	endpoints, err := h.webhookSvc.List(c.Request.Context(), orgID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "list_failed"})
		return
	}
	if endpoints == nil {
		endpoints = []*domain.WebhookEndpoint{}
	}
	c.JSON(http.StatusOK, gin.H{"webhooks": endpoints, "count": len(endpoints)})
}

// Delete DELETE /v1/webhooks/:id
func (h *WebhookHandler) Delete(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	webhookID := c.Param("id")

	if err := h.webhookSvc.Delete(c.Request.Context(), orgID, webhookID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "delete_failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true, "id": webhookID})
}
