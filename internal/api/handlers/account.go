package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/trustlayer/trustlayeros/internal/api/middleware"
	"github.com/trustlayer/trustlayeros/internal/auth"
	"github.com/trustlayer/trustlayeros/internal/mail"
	"go.uber.org/zap"
)

// AccountHandler handles console signup/login and invitation acceptance.
type AccountHandler struct {
	users        *auth.UserService
	mailer       *mail.Sender
	dashboardURL string
	logger       *zap.Logger
}

func NewAccountHandler(users *auth.UserService, mailer *mail.Sender, dashboardURL string, logger *zap.Logger) *AccountHandler {
	return &AccountHandler{users: users, mailer: mailer, dashboardURL: dashboardURL, logger: logger}
}

// Signup POST /v1/account/signup
func (h *AccountHandler) Signup(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
		Name     string `json:"name" binding:"required"`
		OrgName  string `json:"org_name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}

	result, err := h.users.Signup(c.Request.Context(), req.Email, req.Password, req.Name, req.OrgName)
	if err != nil {
		h.mapAuthError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}

// Login POST /v1/account/login
func (h *AccountHandler) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
		OrgID    string `json:"org_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}

	result, err := h.users.Login(c.Request.Context(), req.Email, req.Password, req.OrgID)
	if err != nil {
		h.mapAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// Me GET /v1/account/me
func (h *AccountHandler) Me(c *gin.Context) {
	userID := middleware.GetUserID(c)
	orgID := middleware.GetOrgID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized", "message": "User session required"})
		return
	}

	user, err := h.users.GetUser(c.Request.Context(), userID)
	if err != nil {
		h.mapAuthError(c, err)
		return
	}

	memberships, err := h.users.ListMemberships(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": err.Error()})
		return
	}

	role := middleware.GetRole(c)
	orgName, plan := "", ""
	if id, name, p, err := h.users.GetOrg(c.Request.Context(), orgID); err == nil {
		_ = id
		orgName, plan = name, p
	}

	c.JSON(http.StatusOK, gin.H{
		"user": user,
		"organization": gin.H{
			"id":   orgID,
			"name": orgName,
			"plan": plan,
		},
		"role":            role,
		"memberships":     memberships,
		"platform_admin":  user.PlatformAdmin,
	})
}

// SwitchOrg POST /v1/account/switch-org
func (h *AccountHandler) SwitchOrg(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var req struct {
		OrgID string `json:"org_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}

	result, err := h.users.SwitchOrg(c.Request.Context(), userID, req.OrgID)
	if err != nil {
		h.mapAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// GetInvite GET /v1/account/invites/:token
func (h *AccountHandler) GetInvite(c *gin.Context) {
	inv, err := h.users.GetInvitationByToken(c.Request.Context(), c.Param("token"))
	if err != nil {
		h.mapAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"email":      inv.Email,
		"role":       inv.Role,
		"org_name":   inv.OrgName,
		"invited_by": inv.InviterName,
		"expires_at": inv.ExpiresAt,
	})
}

// AcceptInvite POST /v1/account/invites/:token/accept
func (h *AccountHandler) AcceptInvite(c *gin.Context) {
	var req struct {
		Password string `json:"password"`
		Name     string `json:"name"`
	}
	_ = c.ShouldBindJSON(&req)

	result, err := h.users.AcceptInvitation(c.Request.Context(), c.Param("token"), req.Password, req.Name)
	if err != nil {
		h.mapAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *AccountHandler) mapAuthError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, auth.ErrEmailTaken):
		c.JSON(http.StatusConflict, gin.H{"error": "email_taken", "message": "An account with this email already exists"})
	case errors.Is(err, auth.ErrInvalidCreds):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid_credentials", "message": "Invalid email or password"})
	case errors.Is(err, auth.ErrWeakPassword):
		c.JSON(http.StatusBadRequest, gin.H{"error": "weak_password", "message": err.Error()})
	case errors.Is(err, auth.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "not_found", "message": "Resource not found"})
	case errors.Is(err, auth.ErrInviteExpired):
		c.JSON(http.StatusGone, gin.H{"error": "invite_expired", "message": "This invitation has expired"})
	case errors.Is(err, auth.ErrInviteInvalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": "invite_invalid", "message": "This invitation is no longer valid"})
	case errors.Is(err, auth.ErrAlreadyMember):
		c.JSON(http.StatusConflict, gin.H{"error": "already_member", "message": err.Error()})
	case errors.Is(err, auth.ErrLastAdmin):
		c.JSON(http.StatusBadRequest, gin.H{"error": "last_admin", "message": err.Error()})
	default:
		if strings.Contains(err.Error(), "required") || strings.Contains(err.Error(), "invalid role") {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
			return
		}
		h.logger.Error("account handler error", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": "Something went wrong"})
	}
}

// OrgHandler manages organization members and invitations.
type OrgHandler struct {
	users        *auth.UserService
	mailer       *mail.Sender
	dashboardURL string
	logger       *zap.Logger
}

func NewOrgHandler(users *auth.UserService, mailer *mail.Sender, dashboardURL string, logger *zap.Logger) *OrgHandler {
	return &OrgHandler{users: users, mailer: mailer, dashboardURL: dashboardURL, logger: logger}
}

// GetOrg GET /v1/org
func (h *OrgHandler) GetOrg(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	id, name, plan, err := h.users.GetOrg(c.Request.Context(), orgID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not_found", "message": "Organization not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id, "name": name, "plan": plan})
}

// ListMembers GET /v1/org/members
func (h *OrgHandler) ListMembers(c *gin.Context) {
	members, err := h.users.ListMembers(c.Request.Context(), middleware.GetOrgID(c))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"members": members, "count": len(members)})
}

// UpdateMember PUT /v1/org/members/:id
func (h *OrgHandler) UpdateMember(c *gin.Context) {
	var req struct {
		Role string `json:"role" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}

	err := h.users.UpdateMemberRole(c.Request.Context(), middleware.GetOrgID(c), c.Param("id"), req.Role)
	if err != nil {
		mapOrgError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"updated": true})
}

// RemoveMember DELETE /v1/org/members/:id
func (h *OrgHandler) RemoveMember(c *gin.Context) {
	err := h.users.RemoveMember(c.Request.Context(), middleware.GetOrgID(c), c.Param("id"))
	if err != nil {
		mapOrgError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"removed": true})
}

// ListInvites GET /v1/org/invites
func (h *OrgHandler) ListInvites(c *gin.Context) {
	invites, err := h.users.ListInvitations(c.Request.Context(), middleware.GetOrgID(c))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"invitations": invites, "count": len(invites)})
}

// CreateInvite POST /v1/org/invites
func (h *OrgHandler) CreateInvite(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required"`
		Role  string `json:"role" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}

	inv, err := h.users.CreateInvitation(
		c.Request.Context(),
		middleware.GetOrgID(c),
		req.Email,
		req.Role,
		middleware.GetUserID(c),
	)
	if err != nil {
		mapOrgError(c, err)
		return
	}

	acceptURL := strings.TrimRight(h.dashboardURL, "/") + "/invite/" + inv.Token
	if err := h.mailer.InvitationEmail(inv.Email, inv.InviterName, inv.OrgName, inv.Role, acceptURL); err != nil {
		h.logger.Error("failed to send invitation email", zap.Error(err), zap.String("to", inv.Email))
		// Invite is still created — surface warning so UI can show Mailpit tip
		c.JSON(http.StatusCreated, gin.H{
			"invitation": inv,
			"email_sent": false,
			"warning":    "Invitation created but email could not be sent. Check SMTP/Mailpit.",
			"accept_url": acceptURL,
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"invitation": inv,
		"email_sent": true,
		"accept_url": acceptURL,
	})
}

// RevokeInvite DELETE /v1/org/invites/:id
func (h *OrgHandler) RevokeInvite(c *gin.Context) {
	err := h.users.RevokeInvitation(c.Request.Context(), middleware.GetOrgID(c), c.Param("id"))
	if err != nil {
		mapOrgError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"revoked": true})
}

func mapOrgError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, auth.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "not_found", "message": "Resource not found"})
	case errors.Is(err, auth.ErrAlreadyMember):
		c.JSON(http.StatusConflict, gin.H{"error": "already_member", "message": err.Error()})
	case errors.Is(err, auth.ErrLastAdmin):
		c.JSON(http.StatusBadRequest, gin.H{"error": "last_admin", "message": err.Error()})
	default:
		if strings.Contains(err.Error(), "required") || strings.Contains(err.Error(), "invalid role") {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": err.Error()})
	}
}
