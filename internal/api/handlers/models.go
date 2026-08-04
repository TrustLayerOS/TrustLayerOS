package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/trustlayer/trustlayeros/internal/models"
)

// ModelsHandler serves the model registry from Postgres.
type ModelsHandler struct {
	svc *models.Service
}

func NewModelsHandler(svc *models.Service) *ModelsHandler {
	return &ModelsHandler{svc: svc}
}

// List GET /v1/models
func (h *ModelsHandler) List(c *gin.Context) {
	payload, err := h.svc.WithStatus(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "models_query_failed",
			"message": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, payload)
}

// MetricsSummary GET /v1/models/metrics/summary
func (h *ModelsHandler) MetricsSummary(c *gin.Context) {
	summary, err := h.svc.MetricsSummary(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "metrics_query_failed",
			"message": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, summary)
}
