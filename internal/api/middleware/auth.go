package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/trustlayer/trustlayeros/internal/auth"
)

const (
	ContextOrgID   = "org_id"
	ContextKeyType = "key_type"
	ContextUserID  = "user_id"
)

// Auth validates the Bearer token (API key or JWT) and sets org context.
func Auth(apiKeySvc *auth.APIKeyService, jwtSvc *auth.JWTService) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":   "missing_authorization",
				"message": "Authorization header is required",
			})
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":   "invalid_authorization_format",
				"message": "Authorization header must be: Bearer <token>",
			})
			return
		}

		token := parts[1]

		// Try API key first
		if strings.HasPrefix(token, "tl_") {
			orgID, keyType, err := apiKeySvc.ValidateKey(c.Request.Context(), token)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"error":   "invalid_api_key",
					"message": "Authentication failed",
				})
				return
			}
			c.Set(ContextOrgID, orgID)
			c.Set(ContextKeyType, keyType)
			c.Next()
			return
		}

		// Try JWT
		claims, err := jwtSvc.Validate(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":   "invalid_token",
				"message": "Token is invalid or expired",
			})
			return
		}

		c.Set(ContextOrgID, claims.OrganizationID)
		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextKeyType, "jwt")
		c.Next()
	}
}

// RequireSecretKey ensures the request uses a server-side secret key (not a public key).
func RequireSecretKey() gin.HandlerFunc {
	return func(c *gin.Context) {
		keyType, _ := c.Get(ContextKeyType)
		if keyType == "public" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":   "insufficient_permissions",
				"message": "This endpoint requires a secret API key",
			})
			return
		}
		c.Next()
	}
}

// GetOrgID is a helper to extract org ID from gin context.
func GetOrgID(c *gin.Context) string {
	orgID, _ := c.Get(ContextOrgID)
	s, _ := orgID.(string)
	return s
}
