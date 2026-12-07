package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/trustlayer/trustlayeros/internal/analytics"
	"github.com/trustlayer/trustlayeros/internal/api/middleware"
)

// AnalyticsHandler serves dashboard analytics from Postgres.
type AnalyticsHandler struct {
	query *analytics.QueryService
}

func NewAnalyticsHandler(query *analytics.QueryService) *AnalyticsHandler {
	return &AnalyticsHandler{query: query}
}

// Overview GET /v1/analytics/overview?days=7
func (h *AnalyticsHandler) Overview(c *gin.Context) {
	days := 7
	if d := c.Query("days"); d != "" {
		if v, err := strconv.Atoi(d); err == nil {
			days = v
		}
	}

	overview, err := h.query.GetProjectOverview(
		c.Request.Context(),
		middleware.GetOrgID(c),
		c.Query("project_id"),
		days,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "analytics_failed",
			"message": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, overview)
}
