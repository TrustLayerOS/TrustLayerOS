package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/trustlayer/trustlayeros/internal/auth"
)

type testMembershipReader struct {
	membership *auth.Membership
	err        error
}

func (r testMembershipReader) GetMembership(context.Context, string, string) (*auth.Membership, error) {
	return r.membership, r.err
}

func userSessionRouter(reader membershipReader, handler gin.HandlerFunc) *gin.Engine {
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(ContextKeyType, "jwt")
		c.Set(ContextUserID, "usr_test")
		c.Set(ContextOrgID, "org_test")
		c.Set(ContextRole, "admin")
		c.Next()
	})
	router.Use(RequireUserJWT(reader))
	router.GET("/protected", handler)
	return router
}

func setGinTestMode(t *testing.T) {
	t.Helper()
	mode := gin.Mode()
	gin.SetMode(gin.TestMode)
	t.Cleanup(func() { gin.SetMode(mode) })
}

func TestRequireUserJWTRejectsMissingOrganizationMembership(t *testing.T) {
	setGinTestMode(t)
	router := userSessionRouter(
		testMembershipReader{err: auth.ErrNotFound},
		func(c *gin.Context) { c.Status(http.StatusNoContent) },
	)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/protected", nil))

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusUnauthorized, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), "invalid_user_session") {
		t.Fatalf("response does not identify an invalid user session: %s", response.Body.String())
	}
}

func TestRequireUserJWTUsesCurrentMembershipRole(t *testing.T) {
	setGinTestMode(t)
	var role string
	router := userSessionRouter(
		testMembershipReader{membership: &auth.Membership{Role: "viewer"}},
		func(c *gin.Context) {
			role = GetRole(c)
			c.Status(http.StatusNoContent)
		},
	)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/protected", nil))

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
	if role != "viewer" {
		t.Fatalf("role = %q, want current membership role %q", role, "viewer")
	}
}
