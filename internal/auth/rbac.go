package auth

import "strings"

// Dashboard roles (RBAC) — aligned with TrustLayerDocs security model.
const (
	RoleAdmin     = "admin"
	RoleDeveloper = "developer"
	RoleAnalyst   = "analyst"
	RoleViewer    = "viewer"
)

// ValidRole reports whether role is a known dashboard role.
func ValidRole(role string) bool {
	switch strings.ToLower(role) {
	case RoleAdmin, RoleDeveloper, RoleAnalyst, RoleViewer:
		return true
	default:
		return false
	}
}

// NormalizeRole lowercases and validates; returns empty string if invalid.
func NormalizeRole(role string) string {
	r := strings.ToLower(strings.TrimSpace(role))
	if !ValidRole(r) {
		return ""
	}
	return r
}

// RoleRank returns a numeric rank for hierarchy comparisons (higher = more privilege).
func RoleRank(role string) int {
	switch NormalizeRole(role) {
	case RoleAdmin:
		return 40
	case RoleDeveloper:
		return 30
	case RoleAnalyst:
		return 20
	case RoleViewer:
		return 10
	default:
		return 0
	}
}

// HasMinRole returns true if actorRole is at least as privileged as required.
func HasMinRole(actorRole, required string) bool {
	return RoleRank(actorRole) >= RoleRank(required)
}

// CanManageMembers — Admin only.
func CanManageMembers(role string) bool {
	return NormalizeRole(role) == RoleAdmin
}

// CanManageIntegrations — Admin or Developer (API keys, webhooks, policies).
func CanManageIntegrations(role string) bool {
	r := NormalizeRole(role)
	return r == RoleAdmin || r == RoleDeveloper
}

// CanWriteOps — Admin, Developer, or Analyst (resolve alerts, investigate).
func CanWriteOps(role string) bool {
	r := NormalizeRole(role)
	return r == RoleAdmin || r == RoleDeveloper || r == RoleAnalyst
}

// Permission sets used by RequireAnyRole middleware helpers.
var (
	RolesAll            = []string{RoleAdmin, RoleDeveloper, RoleAnalyst, RoleViewer}
	RolesAdmin          = []string{RoleAdmin}
	RolesIntegrations   = []string{RoleAdmin, RoleDeveloper}
	RolesOpsWrite       = []string{RoleAdmin, RoleDeveloper, RoleAnalyst}
	RolesComplianceRead = []string{RoleAdmin, RoleAnalyst, RoleViewer}
)
