package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/trustlayer/trustlayeros/internal/security"
)

// ReplayGuard rejects reused X-TrustLayer-Nonce values. Missing nonce is allowed
// so older clients keep working; the SDK sends a nonce when it can.
func ReplayGuard(p *security.ReplayProtector) gin.HandlerFunc {
	return func(c *gin.Context) {
		if p == nil {
			c.Next()
			return
		}
		nonce := c.GetHeader("X-TrustLayer-Nonce")
		if nonce == "" {
			c.Next()
			return
		}
		if err := p.CheckAndStore(c.Request.Context(), nonce); err != nil {
			c.AbortWithStatusJSON(http.StatusConflict, gin.H{
				"error":   "replay_detected",
				"message": err.Error(),
			})
			return
		}
		c.Next()
	}
}
