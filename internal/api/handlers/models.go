package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/trustlayer/trustlayeros/internal/calibration"
	"github.com/trustlayer/trustlayeros/internal/mlclient"
	"github.com/trustlayer/trustlayeros/internal/models"
)

// ModelsHandler serves the model registry from Postgres.
type ModelsHandler struct {
	svc *models.Service
	ml  *mlclient.Client
}

func NewModelsHandler(svc *models.Service) *ModelsHandler {
	return &ModelsHandler{svc: svc}
}

// WithML attaches the ML service probe used by GET /v1/models/runtime.
func (h *ModelsHandler) WithML(ml *mlclient.Client) *ModelsHandler {
	h.ml = ml
	return h
}

// Runtime GET /v1/models/runtime. Always 200 so the registry still renders when ML is down.
func (h *ModelsHandler) Runtime(c *gin.Context) {
	if h.ml == nil {
		c.JSON(http.StatusOK, mlclient.RuntimeReport{ML: "down", Status: "down", Voice: "degraded"})
		return
	}
	c.JSON(http.StatusOK, h.ml.Ready(c.Request.Context()))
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

// Thresholds GET /v1/models/thresholds — single allow/verify/block contract.
func (h *ModelsHandler) Thresholds(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"thresholds":           calibration.Get(),
		"human_map":            calibration.HumanMap(),
		"field_provenance":     calibration.Provenance(),
		"can_claim_production": calibration.CanClaimProduction(calibration.Get()),
	})
}

// EnableShadow POST /v1/models/:name/versions/:version/shadow
// Shadow versions score for logging; production still decides.
func (h *ModelsHandler) EnableShadow(c *gin.Context) {
	name := c.Param("name")
	version := c.Param("version")
	if err := h.svc.EnableShadow(c.Request.Context(), name, version); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "shadow_failed", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "shadow", "name": name, "version": version})
}

// Rollback POST /v1/models/:name/versions/:version/rollback
// Promotes a calibrated version to production without a code deploy.
func (h *ModelsHandler) Rollback(c *gin.Context) {
	name := c.Param("name")
	version := c.Param("version")
	if err := h.svc.Rollback(c.Request.Context(), name, version); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "rollback_failed", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "production", "name": name, "version": version})
}
