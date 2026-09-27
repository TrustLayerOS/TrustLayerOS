package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/trustlayer/trustlayeros/internal/api/middleware"
	"github.com/trustlayer/trustlayeros/internal/security"
)

// LogsHandler serves the operational request log for the caller's org.
type LogsHandler struct {
	logs *security.OpLogger
}

func NewLogsHandler(logs *security.OpLogger) *LogsHandler {
	return &LogsHandler{logs: logs}
}

// List GET /v1/logs
func (h *LogsHandler) List(c *gin.Context) {
	if h == nil || h.logs == nil {
		c.JSON(http.StatusOK, gin.H{"logs": []any{}, "count": 0})
		return
	}
	orgID := middleware.GetOrgID(c)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	rows, err := h.logs.List(c.Request.Context(), orgID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "query_failed"})
		return
	}
	if rows == nil {
		rows = []*security.OpEntry{}
	}
	c.JSON(http.StatusOK, gin.H{"logs": rows, "count": len(rows)})
}
