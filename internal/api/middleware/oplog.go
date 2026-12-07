package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/trustlayer/trustlayeros/internal/security"
)

// Operational records the route, status, and a short reason for the caller's org.
// Query strings and bodies are not stored.
func Operational(log *security.OpLogger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if log == nil {
			return
		}
		orgID := GetOrgID(c)
		if orgID == "" {
			return
		}
		route := c.FullPath()
		if route == "" {
			route = c.Request.URL.Path
		}
		status := c.Writer.Status()
		if status == 0 {
			status = 200
		}
		projectID := GetProjectID(c)
		if projectID == "" {
			projectID = c.Query("project_id")
		}
		log.Write(c.Request.Context(), security.OpEntry{
			OrganizationID: orgID,
			ProjectID:      projectID,
			Method:         c.Request.Method,
			Route:          route,
			Status:         status,
			Reason:         security.ReasonFor(status, ""),
		})
	}
}
