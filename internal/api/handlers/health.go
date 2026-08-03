package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Health returns a simple liveness check.
func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "trustlayeros",
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}
