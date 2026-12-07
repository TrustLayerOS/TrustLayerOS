package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestResolveProjectScope(t *testing.T) {
	tests := []struct {
		name        string
		keyType     string
		keyProject  string
		requested   string
		wantProject string
		wantAllowed bool
	}{
		{
			name:        "organization user chooses a project",
			keyType:     "jwt",
			requested:   "project-b",
			wantProject: "project-b",
			wantAllowed: true,
		},
		{
			name:        "project key defaults to its bound project",
			keyType:     "secret",
			keyProject:  "project-a",
			wantProject: "project-a",
			wantAllowed: true,
		},
		{
			name:        "project key can request its own project",
			keyType:     "public",
			keyProject:  "project-a",
			requested:   "project-a",
			wantProject: "project-a",
			wantAllowed: true,
		},
		{
			name:        "project key cannot request a different project",
			keyType:     "secret",
			keyProject:  "project-a",
			requested:   "project-b",
			wantAllowed: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
			ctx.Set(ContextKeyType, tt.keyType)
			ctx.Set(ContextProjectID, tt.keyProject)

			projectID, allowed := ResolveProjectScope(ctx, tt.requested)
			if projectID != tt.wantProject || allowed != tt.wantAllowed {
				t.Fatalf("ResolveProjectScope() = (%q, %t), want (%q, %t)",
					projectID, allowed, tt.wantProject, tt.wantAllowed)
			}
		})
	}
}
