package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/trustlayer/trustlayeros/internal/security"
)

// ReplayGuard rejects reused X-TrustLayer-Nonce values.
// Event ingest requires a nonce (authenticity / liveness proofs are replay-sensitive).
func ReplayGuard(p *security.ReplayProtector) gin.HandlerFunc {
	return func(c *gin.Context) {
		if p == nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"error":   "replay_unavailable",
				"message": "replay protection is required",
			})
			return
		}
		nonce := c.GetHeader("X-TrustLayer-Nonce")
		if nonce == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error":   "nonce_required",
				"message": "X-TrustLayer-Nonce is required for event ingest",
			})
			return
		}
		if err := p.CheckAndStore(c.Request.Context(), nonce); err != nil {
			status := http.StatusConflict
			if strings.Contains(err.Error(), "unavailable") {
				status = http.StatusServiceUnavailable
			}
			c.AbortWithStatusJSON(status, gin.H{
				"error":   "replay_detected",
				"message": err.Error(),
			})
			return
		}
		c.Next()
	}
}
