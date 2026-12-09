package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/trustlayer/trustlayeros/internal/auth"
)

const (
	ContextOrgID         = "org_id"
	ContextProjectID     = "project_id"
	ContextKeyType       = "key_type"
	ContextUserID        = "user_id"
	ContextRole          = "role"
	ContextPlatformAdmin = "platform_admin"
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
			orgID, keyType, projectID, err := apiKeySvc.ValidateKeyWithProject(c.Request.Context(), token)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"error":   "invalid_api_key",
					"message": "Authentication failed",
				})
				return
			}
			c.Set(ContextOrgID, orgID)
			c.Set(ContextProjectID, projectID)
			c.Set(ContextKeyType, keyType)
			c.Set(ContextRole, "") // API keys are not role-scoped; use RequireSecretKey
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
		c.Set(ContextRole, auth.NormalizeRole(claims.Role))
		c.Next()
	}
}

// RequireSecretKey ensures the request uses a server-side secret key or a user JWT
// (not a public client key).
func RequireSecretKey() gin.HandlerFunc {
	return func(c *gin.Context) {
		keyType, _ := c.Get(ContextKeyType)
		if keyType == "public" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":   "insufficient_permissions",
				"message": "This endpoint requires a secret API key or user session",
			})
			return
		}
		c.Next()
	}
}

type membershipReader interface {
	GetMembership(ctx context.Context, userID, orgID string) (*auth.Membership, error)
}

// RequireUserJWT ensures the caller has a current organization membership,
// rather than only a cryptographically valid but stale dashboard token.
func RequireUserJWT(users membershipReader) gin.HandlerFunc {
	return func(c *gin.Context) {
		keyType, _ := c.Get(ContextKeyType)
		userID := GetUserID(c)
		if keyType != "jwt" || userID == "" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":   "user_session_required",
				"message": "This endpoint requires a logged-in user session",
			})
			return
		}
		if users == nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error":   "session_validation_unavailable",
				"message": "Unable to validate this user session",
			})
			return
		}

		membership, err := users.GetMembership(c.Request.Context(), userID, GetOrgID(c))
		if errors.Is(err, auth.ErrNotFound) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":   "invalid_user_session",
				"message": "Your organization session is no longer valid. Please sign in again.",
			})
			return
		}
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error":   "session_validation_failed",
				"message": "Unable to validate this user session",
			})
			return
		}

		c.Set(ContextRole, auth.NormalizeRole(membership.Role))
		c.Next()
	}
}

// RequireAnyRole allows the request when the JWT role is one of the listed roles.
// API keys (no role) are rejected — use RequireSecretKey for key-based admin APIs.
func RequireAnyRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		if n := auth.NormalizeRole(r); n != "" {
			allowed[n] = struct{}{}
		}
	}

	return func(c *gin.Context) {
		keyType, _ := c.Get(ContextKeyType)

		// Programmatic API keys are org-scoped; RBAC applies to user JWTs only.
		// Pair with RequireSecretKey() when public keys must be blocked.
		if keyType == "secret" || keyType == "public" {
			c.Next()
			return
		}

		role := GetRole(c)
		if _, ok := allowed[role]; !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":   "insufficient_role",
				"message": "Your role does not allow this action",
			})
			return
		}
		c.Next()
	}
}

// RequirePlatformAdmin allows only a logged-in console user marked platform_admin.
// API keys are rejected — HQ is never available via a tenant secret key.
func RequirePlatformAdmin(users *auth.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString(ContextKeyType) != "jwt" || GetUserID(c) == "" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":   "user_session_required",
				"message": "Platform HQ requires a logged-in TrustLayer operator",
			})
			return
		}
		if users == nil || !users.IsPlatformAdmin(c.Request.Context(), GetUserID(c)) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":   "platform_admin_required",
				"message": "This surface is for TrustLayer operators only",
			})
			return
		}
		c.Set(ContextPlatformAdmin, true)
		c.Next()
	}
}

// GetOrgID extracts org ID from gin context.
func GetOrgID(c *gin.Context) string {
	orgID, _ := c.Get(ContextOrgID)
	s, _ := orgID.(string)
	return s
}

func GetProjectID(c *gin.Context) string {
	projectID, _ := c.Get(ContextProjectID)
	s, _ := projectID.(string)
	return s
}

// ResolveProjectScope keeps project API keys bound to their project while
// allowing authenticated organization users to choose an optional scope.
func ResolveProjectScope(c *gin.Context, requested string) (string, bool) {
	if GetKeyType(c) == "jwt" {
		return requested, true
	}
	keyProjectID := GetProjectID(c)
	if keyProjectID == "" {
		return requested, true
	}
	if requested != "" && requested != keyProjectID {
		return "", false
	}
	return keyProjectID, true
}

func GetKeyType(c *gin.Context) string {
	keyType, _ := c.Get(ContextKeyType)
	s, _ := keyType.(string)
	return s
}

// SessionScopeAllowed keeps user sessions organization-scoped and API-key
// sessions bound to the project associated with that key.
func SessionScopeAllowed(c *gin.Context, organizationID, projectID string) bool {
	if orgID := GetOrgID(c); orgID != "" && orgID != organizationID {
		return false
	}
	if GetKeyType(c) == "jwt" {
		return true
	}
	keyProjectID := GetProjectID(c)
	return keyProjectID == "" || keyProjectID == projectID
}

// GetUserID extracts user ID from gin context.
func GetUserID(c *gin.Context) string {
	userID, _ := c.Get(ContextUserID)
	s, _ := userID.(string)
	return s
}

// GetRole extracts RBAC role from gin context.
func GetRole(c *gin.Context) string {
	role, _ := c.Get(ContextRole)
	s, _ := role.(string)
	return s
}
