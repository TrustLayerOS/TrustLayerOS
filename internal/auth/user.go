package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailTaken       = errors.New("email already registered")
	ErrInvalidCreds     = errors.New("invalid email or password")
	ErrNotFound         = errors.New("not found")
	ErrInviteExpired    = errors.New("invitation expired")
	ErrInviteInvalid    = errors.New("invitation is not valid")
	ErrAlreadyMember    = errors.New("user is already a member of this organization")
	ErrLastAdmin        = errors.New("cannot remove or demote the last admin")
	ErrForbidden        = errors.New("forbidden")
	ErrWeakPassword     = errors.New("password must be at least 8 characters")
)

// User is a dashboard console account.
type User struct {
	ID             string     `json:"id"`
	Email          string     `json:"email"`
	Name           string     `json:"name"`
	EmailVerified  bool       `json:"email_verified"`
	PlatformAdmin  bool       `json:"platform_admin"`
	CreatedAt      time.Time  `json:"created_at"`
	LastLoginAt    *time.Time `json:"last_login_at,omitempty"`
}

// Membership links a user to an organization with a role.
type Membership struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organization_id"`
	UserID         string    `json:"user_id"`
	Role           string    `json:"role"`
	JoinedAt       time.Time `json:"joined_at"`
	OrgName        string    `json:"org_name,omitempty"`
	UserEmail      string    `json:"user_email,omitempty"`
	UserName       string    `json:"user_name,omitempty"`
}

// Invitation is a pending org invite.
type Invitation struct {
	ID             string     `json:"id"`
	OrganizationID string     `json:"organization_id"`
	OrgName        string     `json:"org_name,omitempty"`
	Email          string     `json:"email"`
	Role           string     `json:"role"`
	Token          string     `json:"token,omitempty"`
	InvitedBy      string     `json:"invited_by"`
	InviterName    string     `json:"inviter_name,omitempty"`
	Status         string     `json:"status"`
	ExpiresAt      time.Time  `json:"expires_at"`
	AcceptedAt     *time.Time `json:"accepted_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

// AuthResult is returned after signup/login/accept-invite.
type AuthResult struct {
	Token        string `json:"token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	User         *User  `json:"user"`
	Organization struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Plan string `json:"plan"`
	} `json:"organization"`
	Role          string `json:"role"`
	PlatformAdmin bool   `json:"platform_admin"`
}

// UserService manages console users, orgs, membership, and invites.
type UserService struct {
	db     *pgxpool.Pool
	jwtSvc *JWTService
}

func NewUserService(db *pgxpool.Pool, jwtSvc *JWTService) *UserService {
	return &UserService{db: db, jwtSvc: jwtSvc}
}

const sessionTTL = 7 * 24 * time.Hour

func hashPassword(password string) (string, error) {
	if len(password) < 8 {
		return "", ErrWeakPassword
	}
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func newID(prefix string) string {
	return prefix + "_" + uuid.New().String()
}

func randomToken(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// Signup creates a user, organization, admin membership, and default project.
func (s *UserService) Signup(ctx context.Context, email, password, name, orgName string) (*AuthResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	name = strings.TrimSpace(name)
	orgName = strings.TrimSpace(orgName)
	if email == "" || name == "" || orgName == "" {
		return nil, fmt.Errorf("email, name, and organization name are required")
	}

	hash, err := hashPassword(password)
	if err != nil {
		return nil, err
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE LOWER(email) = $1)`, email).Scan(&exists); err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrEmailTaken
	}

	now := time.Now().UTC()
	userID := newID("usr")
	orgID := newID("org")
	memberID := newID("mem")
	projectID := newID("proj")

	_, err = tx.Exec(ctx, `
		INSERT INTO users (id, email, password_hash, name, email_verified, created_at, updated_at, last_login_at)
		VALUES ($1, $2, $3, $4, FALSE, $5, $5, $5)`,
		userID, email, hash, name, now,
	)
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO organizations (id, name, plan, created_at, updated_at)
		VALUES ($1, $2, 'free', $3, $3)`,
		orgID, orgName, now,
	)
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO org_members (id, organization_id, user_id, role, joined_at)
		VALUES ($1, $2, $3, $4, $5)`,
		memberID, orgID, userID, RoleAdmin, now,
	)
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO projects (id, organization_id, name, created_at)
		VALUES ($1, $2, $3, $4)`,
		projectID, orgID, "Default Project", now,
	)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return s.buildAuthResult(userID, email, name, orgID, orgName, "free", RoleAdmin, &now)
}

// Login authenticates and returns a JWT for the user's primary (first) org membership.
// Optional orgID selects a specific organization when the user belongs to several.
func (s *UserService) Login(ctx context.Context, email, password, orgID string) (*AuthResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	var user User
	var hash string
	err := s.db.QueryRow(ctx, `
		SELECT id, email, password_hash, name, email_verified, created_at, last_login_at
		FROM users WHERE LOWER(email) = $1`, email,
	).Scan(&user.ID, &user.Email, &hash, &user.Name, &user.EmailVerified, &user.CreatedAt, &user.LastLoginAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvalidCreds
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return nil, ErrInvalidCreds
	}

	membership, err := s.pickMembership(ctx, user.ID, orgID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	_, _ = s.db.Exec(ctx, `UPDATE users SET last_login_at = $1, updated_at = $1 WHERE id = $2`, now, user.ID)

	return s.buildAuthResult(user.ID, user.Email, user.Name, membership.OrganizationID, membership.OrgName, membership.plan, membership.Role, &now)
}

type membershipRow struct {
	Membership
	plan string
}

func (s *UserService) pickMembership(ctx context.Context, userID, orgID string) (*membershipRow, error) {
	q := `
		SELECT m.id, m.organization_id, m.user_id, m.role, m.joined_at, o.name, o.plan
		FROM org_members m
		JOIN organizations o ON o.id = m.organization_id
		WHERE m.user_id = $1`
	args := []any{userID}
	if orgID != "" {
		q += ` AND m.organization_id = $2`
		args = append(args, orgID)
	}
	q += ` ORDER BY m.joined_at ASC LIMIT 1`

	var row membershipRow
	err := s.db.QueryRow(ctx, q, args...).Scan(
		&row.ID, &row.OrganizationID, &row.UserID, &row.Role, &row.JoinedAt, &row.OrgName, &row.plan,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("no organization membership found")
		}
		return nil, err
	}
	return &row, nil
}

func (s *UserService) buildAuthResult(userID, email, name, orgID, orgName, plan, role string, lastLogin *time.Time) (*AuthResult, error) {
	token, err := s.jwtSvc.Generate(userID, orgID, role, sessionTTL)
	if err != nil {
		return nil, err
	}
	platformAdmin := s.IsPlatformAdmin(context.Background(), userID)
	res := &AuthResult{
		Token:     token,
		TokenType: "Bearer",
		ExpiresIn: int(sessionTTL.Seconds()),
		User: &User{
			ID:            userID,
			Email:         email,
			Name:          name,
			PlatformAdmin: platformAdmin,
			LastLoginAt:   lastLogin,
		},
		Role:          role,
		PlatformAdmin: platformAdmin,
	}
	res.Organization.ID = orgID
	res.Organization.Name = orgName
	res.Organization.Plan = plan
	return res, nil
}

// EnsurePlatformSchema adds HQ columns on existing databases.
func (s *UserService) EnsurePlatformSchema(ctx context.Context) error {
	_, err := s.db.Exec(ctx, `
		ALTER TABLE users
		    ADD COLUMN IF NOT EXISTS platform_admin BOOLEAN NOT NULL DEFAULT FALSE`)
	return err
}

// IsPlatformAdmin reports whether this console user can open HQ (all tenants).
func (s *UserService) IsPlatformAdmin(ctx context.Context, userID string) bool {
	var ok bool
	err := s.db.QueryRow(ctx, `
		SELECT COALESCE(platform_admin, false) FROM users WHERE id = $1`, userID,
	).Scan(&ok)
	return err == nil && ok
}

// EnsurePlatformAdmins grants HQ access to the given emails.
// If emails is empty and grantFirstUser is true, the earliest user is granted
// (local/dev only — never rely on this in production).
func (s *UserService) EnsurePlatformAdmins(ctx context.Context, emails []string, grantFirstUser bool) error {
	normalized := make([]string, 0, len(emails))
	for _, e := range emails {
		e = strings.ToLower(strings.TrimSpace(e))
		if e != "" {
			normalized = append(normalized, e)
		}
	}
	if len(normalized) > 0 {
		_, err := s.db.Exec(ctx, `
			UPDATE users SET platform_admin = true, updated_at = NOW()
			WHERE LOWER(email) = ANY($1)`, normalized)
		return err
	}
	if !grantFirstUser {
		return nil
	}
	_, err := s.db.Exec(ctx, `
		UPDATE users SET platform_admin = true, updated_at = NOW()
		WHERE id = (SELECT id FROM users ORDER BY created_at ASC LIMIT 1)
		  AND NOT EXISTS (SELECT 1 FROM users WHERE platform_admin = true)`)
	return err
}

// EnsureDemoUser seeds a console login that belongs to the same organization the
// demo API keys are issued against, so sessions created by the media demo are
// visible in the dashboard instead of landing in an org nobody can log into.
// Idempotent, and a no-op outside development.
func (s *UserService) EnsureDemoUser(ctx context.Context, orgID, orgName, email, password string, dev bool) error {
	if !dev {
		return nil
	}
	orgID = strings.TrimSpace(orgID)
	email = strings.ToLower(strings.TrimSpace(email))
	if orgID == "" || email == "" {
		return nil
	}

	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	now := time.Now().UTC()

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO organizations (id, name, plan, created_at, updated_at)
		VALUES ($1, $2, 'enterprise', $3, $3)
		ON CONFLICT (id) DO NOTHING`,
		orgID, orgName, now,
	)
	if err != nil {
		return err
	}

	var userID string
	err = tx.QueryRow(ctx, `SELECT id FROM users WHERE LOWER(email) = $1`, email).Scan(&userID)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		userID = newID("usr")
		_, err = tx.Exec(ctx, `
			INSERT INTO users (id, email, password_hash, name, email_verified, created_at, updated_at)
			VALUES ($1, $2, $3, $4, TRUE, $5, $5)`,
			userID, email, hash, "Demo User", now,
		)
		if err != nil {
			return err
		}
	case err != nil:
		return err
	default:
		// Keep the well-known demo password in sync for local compose demos.
		_, err = tx.Exec(ctx, `
			UPDATE users SET password_hash = $1, email_verified = TRUE, updated_at = $2
			WHERE id = $3`, hash, now, userID)
		if err != nil {
			return err
		}
	}

	var memberExists bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM org_members WHERE organization_id = $1 AND user_id = $2
		)`, orgID, userID).Scan(&memberExists); err != nil {
		return err
	}
	if !memberExists {
		_, err = tx.Exec(ctx, `
			INSERT INTO org_members (id, organization_id, user_id, role, joined_at)
			VALUES ($1, $2, $3, $4, $5)`,
			newID("mem"), orgID, userID, RoleAdmin, now,
		)
		if err != nil {
			return err
		}
	}

	var projectExists bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM projects WHERE organization_id = $1)`, orgID).Scan(&projectExists); err != nil {
		return err
	}
	if !projectExists {
		_, err = tx.Exec(ctx, `
			INSERT INTO projects (id, organization_id, name, created_at)
			VALUES ($1, $2, $3, $4)`,
			newID("proj"), orgID, "Demo Project", now,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

// GetUser returns a user by ID.
func (s *UserService) GetUser(ctx context.Context, userID string) (*User, error) {
	var u User
	err := s.db.QueryRow(ctx, `
		SELECT id, email, name, email_verified, COALESCE(platform_admin, false), created_at, last_login_at
		FROM users WHERE id = $1`, userID,
	).Scan(&u.ID, &u.Email, &u.Name, &u.EmailVerified, &u.PlatformAdmin, &u.CreatedAt, &u.LastLoginAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

// GetMembership returns the membership for a user in an org.
func (s *UserService) GetMembership(ctx context.Context, userID, orgID string) (*Membership, error) {
	var m Membership
	err := s.db.QueryRow(ctx, `
		SELECT m.id, m.organization_id, m.user_id, m.role, m.joined_at, o.name
		FROM org_members m
		JOIN organizations o ON o.id = m.organization_id
		WHERE m.user_id = $1 AND m.organization_id = $2`,
		userID, orgID,
	).Scan(&m.ID, &m.OrganizationID, &m.UserID, &m.Role, &m.JoinedAt, &m.OrgName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &m, nil
}

// ListMemberships returns all org memberships for a user.
func (s *UserService) ListMemberships(ctx context.Context, userID string) ([]Membership, error) {
	rows, err := s.db.Query(ctx, `
		SELECT m.id, m.organization_id, m.user_id, m.role, m.joined_at, o.name
		FROM org_members m
		JOIN organizations o ON o.id = m.organization_id
		WHERE m.user_id = $1
		ORDER BY m.joined_at ASC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Membership
	for rows.Next() {
		var m Membership
		if err := rows.Scan(&m.ID, &m.OrganizationID, &m.UserID, &m.Role, &m.JoinedAt, &m.OrgName); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// SwitchOrg issues a new JWT scoped to another organization the user belongs to.
func (s *UserService) SwitchOrg(ctx context.Context, userID, orgID string) (*AuthResult, error) {
	user, err := s.GetUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	m, err := s.pickMembership(ctx, userID, orgID)
	if err != nil {
		return nil, err
	}
	return s.buildAuthResult(user.ID, user.Email, user.Name, m.OrganizationID, m.OrgName, m.plan, m.Role, user.LastLoginAt)
}

// ListMembers returns all members of an organization.
func (s *UserService) ListMembers(ctx context.Context, orgID string) ([]Membership, error) {
	rows, err := s.db.Query(ctx, `
		SELECT m.id, m.organization_id, m.user_id, m.role, m.joined_at, u.email, u.name
		FROM org_members m
		JOIN users u ON u.id = m.user_id
		WHERE m.organization_id = $1
		ORDER BY m.joined_at ASC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Membership
	for rows.Next() {
		var m Membership
		if err := rows.Scan(&m.ID, &m.OrganizationID, &m.UserID, &m.Role, &m.JoinedAt, &m.UserEmail, &m.UserName); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// UpdateMemberRole changes a member's role. Prevents demoting the last admin.
func (s *UserService) UpdateMemberRole(ctx context.Context, orgID, memberID, newRole string) error {
	newRole = NormalizeRole(newRole)
	if newRole == "" {
		return fmt.Errorf("invalid role")
	}

	var userID, currentRole string
	err := s.db.QueryRow(ctx, `
		SELECT user_id, role FROM org_members WHERE id = $1 AND organization_id = $2`,
		memberID, orgID,
	).Scan(&userID, &currentRole)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	if currentRole == RoleAdmin && newRole != RoleAdmin {
		if err := s.ensureNotLastAdmin(ctx, orgID, userID); err != nil {
			return err
		}
	}

	_, err = s.db.Exec(ctx, `
		UPDATE org_members SET role = $1 WHERE id = $2 AND organization_id = $3`,
		newRole, memberID, orgID,
	)
	return err
}

// RemoveMember removes a user from the org. Prevents removing the last admin.
func (s *UserService) RemoveMember(ctx context.Context, orgID, memberID string) error {
	var userID, role string
	err := s.db.QueryRow(ctx, `
		SELECT user_id, role FROM org_members WHERE id = $1 AND organization_id = $2`,
		memberID, orgID,
	).Scan(&userID, &role)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	if role == RoleAdmin {
		if err := s.ensureNotLastAdmin(ctx, orgID, userID); err != nil {
			return err
		}
	}

	_, err = s.db.Exec(ctx, `DELETE FROM org_members WHERE id = $1 AND organization_id = $2`, memberID, orgID)
	return err
}

func (s *UserService) ensureNotLastAdmin(ctx context.Context, orgID, excludeUserID string) error {
	var count int
	err := s.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM org_members
		WHERE organization_id = $1 AND role = $2 AND user_id <> $3`,
		orgID, RoleAdmin, excludeUserID,
	).Scan(&count)
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrLastAdmin
	}
	return nil
}

// CreateInvitation creates a pending invite. Caller must send the email.
func (s *UserService) CreateInvitation(ctx context.Context, orgID, email, role, invitedBy string) (*Invitation, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	role = NormalizeRole(role)
	if email == "" || role == "" {
		return nil, fmt.Errorf("email and valid role are required")
	}

	// Already a member?
	var memberExists bool
	err := s.db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM org_members m
			JOIN users u ON u.id = m.user_id
			WHERE m.organization_id = $1 AND LOWER(u.email) = $2
		)`, orgID, email,
	).Scan(&memberExists)
	if err != nil {
		return nil, err
	}
	if memberExists {
		return nil, ErrAlreadyMember
	}

	// Revoke any prior pending invites for same email+org
	_, _ = s.db.Exec(ctx, `
		UPDATE invitations SET status = 'revoked'
		WHERE organization_id = $1 AND LOWER(email) = $2 AND status = 'pending'`,
		orgID, email,
	)

	token, err := randomToken(32)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	inv := &Invitation{
		ID:             newID("inv"),
		OrganizationID: orgID,
		Email:          email,
		Role:           role,
		Token:          token,
		InvitedBy:      invitedBy,
		Status:         "pending",
		ExpiresAt:      now.Add(7 * 24 * time.Hour),
		CreatedAt:      now,
	}

	_, err = s.db.Exec(ctx, `
		INSERT INTO invitations (id, organization_id, email, role, token, invited_by, status, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		inv.ID, inv.OrganizationID, inv.Email, inv.Role, inv.Token, inv.InvitedBy, inv.Status, inv.ExpiresAt, inv.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	_ = s.db.QueryRow(ctx, `SELECT name FROM organizations WHERE id = $1`, orgID).Scan(&inv.OrgName)
	_ = s.db.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, invitedBy).Scan(&inv.InviterName)

	return inv, nil
}

// GetInvitationByToken returns a pending invite by token.
func (s *UserService) GetInvitationByToken(ctx context.Context, token string) (*Invitation, error) {
	var inv Invitation
	err := s.db.QueryRow(ctx, `
		SELECT i.id, i.organization_id, o.name, i.email, i.role, i.token, i.invited_by,
		       COALESCE(u.name, ''), i.status, i.expires_at, i.accepted_at, i.created_at
		FROM invitations i
		JOIN organizations o ON o.id = i.organization_id
		LEFT JOIN users u ON u.id = i.invited_by
		WHERE i.token = $1`, token,
	).Scan(
		&inv.ID, &inv.OrganizationID, &inv.OrgName, &inv.Email, &inv.Role, &inv.Token,
		&inv.InvitedBy, &inv.InviterName, &inv.Status, &inv.ExpiresAt, &inv.AcceptedAt, &inv.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if inv.Status != "pending" {
		return nil, ErrInviteInvalid
	}
	if time.Now().UTC().After(inv.ExpiresAt) {
		_, _ = s.db.Exec(ctx, `UPDATE invitations SET status = 'expired' WHERE id = $1`, inv.ID)
		return nil, ErrInviteExpired
	}
	return &inv, nil
}

// ListInvitations returns pending invites for an org.
func (s *UserService) ListInvitations(ctx context.Context, orgID string) ([]Invitation, error) {
	rows, err := s.db.Query(ctx, `
		SELECT i.id, i.organization_id, o.name, i.email, i.role, i.invited_by,
		       COALESCE(u.name, ''), i.status, i.expires_at, i.accepted_at, i.created_at
		FROM invitations i
		JOIN organizations o ON o.id = i.organization_id
		LEFT JOIN users u ON u.id = i.invited_by
		WHERE i.organization_id = $1 AND i.status = 'pending'
		ORDER BY i.created_at DESC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Invitation
	for rows.Next() {
		var inv Invitation
		if err := rows.Scan(
			&inv.ID, &inv.OrganizationID, &inv.OrgName, &inv.Email, &inv.Role, &inv.InvitedBy,
			&inv.InviterName, &inv.Status, &inv.ExpiresAt, &inv.AcceptedAt, &inv.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, inv)
	}
	return out, rows.Err()
}

// RevokeInvitation marks an invite as revoked.
func (s *UserService) RevokeInvitation(ctx context.Context, orgID, inviteID string) error {
	tag, err := s.db.Exec(ctx, `
		UPDATE invitations SET status = 'revoked'
		WHERE id = $1 AND organization_id = $2 AND status = 'pending'`,
		inviteID, orgID,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// AcceptInvitation adds the user to the org. Creates a user account when needed.
func (s *UserService) AcceptInvitation(ctx context.Context, token, password, name string) (*AuthResult, error) {
	inv, err := s.GetInvitationByToken(ctx, token)
	if err != nil {
		return nil, err
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var userID string
	var existingName string
	err = tx.QueryRow(ctx, `SELECT id, name FROM users WHERE LOWER(email) = $1`, inv.Email).Scan(&userID, &existingName)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	now := time.Now().UTC()

	if userID == "" {
		// New user — require password + name
		if strings.TrimSpace(password) == "" {
			return nil, ErrWeakPassword
		}
		if strings.TrimSpace(name) == "" {
			name = strings.Split(inv.Email, "@")[0]
		}
		hash, err := hashPassword(password)
		if err != nil {
			return nil, err
		}
		userID = newID("usr")
		_, err = tx.Exec(ctx, `
			INSERT INTO users (id, email, password_hash, name, email_verified, created_at, updated_at, last_login_at)
			VALUES ($1, $2, $3, $4, TRUE, $5, $5, $5)`,
			userID, inv.Email, hash, strings.TrimSpace(name), now,
		)
		if err != nil {
			return nil, err
		}
		existingName = strings.TrimSpace(name)
	} else {
		// Existing user accepting invite — password not required
	}

	// Already member?
	var already bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM org_members WHERE organization_id = $1 AND user_id = $2)`,
		inv.OrganizationID, userID,
	).Scan(&already); err != nil {
		return nil, err
	}
	if already {
		return nil, ErrAlreadyMember
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO org_members (id, organization_id, user_id, role, invited_by, joined_at)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		newID("mem"), inv.OrganizationID, userID, inv.Role, inv.InvitedBy, now,
	)
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(ctx, `
		UPDATE invitations SET status = 'accepted', accepted_at = $1 WHERE id = $2`,
		now, inv.ID,
	)
	if err != nil {
		return nil, err
	}

	var plan string
	if err := tx.QueryRow(ctx, `SELECT plan FROM organizations WHERE id = $1`, inv.OrganizationID).Scan(&plan); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return s.buildAuthResult(userID, inv.Email, existingName, inv.OrganizationID, inv.OrgName, plan, inv.Role, &now)
}

// GetOrg returns basic org info.
func (s *UserService) GetOrg(ctx context.Context, orgID string) (id, name, plan string, err error) {
	err = s.db.QueryRow(ctx, `SELECT id, name, plan FROM organizations WHERE id = $1`, orgID).Scan(&id, &name, &plan)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return
}
