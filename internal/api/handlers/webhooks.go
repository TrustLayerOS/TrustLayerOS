package handlers

import (
	"errors"
	"net/http"
	"strconv"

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
		if errors.Is(err, webhook.ErrInvalidWebhookURL) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_webhook_url", "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "registration_failed", "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":              endpoint.ID,
		"organization_id": endpoint.OrganizationID,
		"url":             endpoint.URL,
		"events":          endpoint.Events,
		"secret":          endpoint.Secret,
		"active":          endpoint.Active,
		"created_at":      endpoint.CreatedAt,
		"warning":         "Store the webhook secret securely. It is only returned at creation.",
	})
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

// GetDeliveries GET /v1/webhooks/:id/deliveries
func (h *WebhookHandler) GetDeliveries(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	webhookID := c.Param("id")

	limit := 50
	offset := 0
	if l := c.Query("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 200 {
			limit = v
		}
	}
	if o := c.Query("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil {
			offset = v
		}
	}

	deliveries, err := h.webhookSvc.ListDeliveries(c.Request.Context(), orgID, webhookID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "query_failed"})
		return
	}
	if deliveries == nil {
		deliveries = []*domain.WebhookDelivery{}
	}
	c.JSON(http.StatusOK, gin.H{"deliveries": deliveries, "count": len(deliveries)})
}
