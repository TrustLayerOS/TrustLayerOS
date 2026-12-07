package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/trustlayer/trustlayeros/internal/api/middleware"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/engine/evaluate"
	"github.com/trustlayer/trustlayeros/internal/events"
	"github.com/trustlayer/trustlayeros/internal/security"
	"github.com/trustlayer/trustlayeros/internal/session"
	"github.com/trustlayer/trustlayeros/internal/webhook"
)

// SessionHandler handles session lifecycle endpoints.
type SessionHandler struct {
	sessionSvc *session.Service
	eventsSvc  *events.Service
	evaluator  *evaluate.Service
	webhookSvc *webhook.Service
	db         *pgxpool.Pool
	challenges *security.ChallengeIssuer
}

func NewSessionHandler(
	sessionSvc *session.Service,
	eventsSvc *events.Service,
	evaluator *evaluate.Service,
	webhookSvc *webhook.Service,
	db *pgxpool.Pool,
) *SessionHandler {
	return &SessionHandler{
		sessionSvc: sessionSvc,
		eventsSvc:  eventsSvc,
		evaluator:  evaluator,
		webhookSvc: webhookSvc,
		db:         db,
	}
}

// WithChallenges enables server-issued liveness challenge endpoints.
func (h *SessionHandler) WithChallenges(ch *security.ChallengeIssuer) *SessionHandler {
	h.challenges = ch
	return h
}

// ListSessions GET /v1/sessions
func (h *SessionHandler) ListSessions(c *gin.Context) {
	orgID := middleware.GetOrgID(c)

	limit := 50
	offset := 0
	if l := c.Query("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 200 {
			limit = v
		}
	}
	if o := c.Query("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil {
			offset = v
		}
	}
	statusFilter := c.Query("status")
	projectID := c.Query("project_id")
	if middleware.GetKeyType(c) != "jwt" && middleware.GetProjectID(c) != "" {
		if projectID != "" && projectID != middleware.GetProjectID(c) {
			c.JSON(http.StatusForbidden, gin.H{"error": "project_key_mismatch"})
			return
		}
		projectID = middleware.GetProjectID(c)
	}

	baseQuery := `SELECT id, organization_id, COALESCE(project_id, ''), user_id, type, status,
	              risk_threshold, trust_score, risk_score, created_at, completed_at,
	              modules, metadata->>'recommendation', metadata->>'top_reason'
	              FROM sessions
	              WHERE organization_id = $1 AND ($2 = '' OR project_id = $2)`
	args := []interface{}{orgID, projectID}

	if statusFilter != "" {
		args = append(args, statusFilter)
		baseQuery += fmt.Sprintf(" AND status = $%d", len(args))
	}
	baseQuery += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	args = append(args, limit, offset)

	rows, err := h.db.Query(c.Request.Context(), baseQuery, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "query_failed", "message": err.Error()})
		return
	}
	defer rows.Close()

	type sessionRow struct {
		ID             string     `json:"id"`
		OrganizationID string     `json:"organization_id"`
		ProjectID      string     `json:"project_id,omitempty"`
		UserID         *string    `json:"user_id,omitempty"`
		Type           string     `json:"type"`
		Status         string     `json:"status"`
		RiskThreshold  int        `json:"risk_threshold"`
		TrustScore     *float64   `json:"trust_score,omitempty"`
		RiskScore      *float64   `json:"risk_score,omitempty"`
		CreatedAt      time.Time  `json:"created_at"`
		CompletedAt    *time.Time `json:"completed_at,omitempty"`
		Modules        []string   `json:"modules,omitempty"`
		Recommendation *string    `json:"recommendation,omitempty"`
		TopReason      *string    `json:"top_reason,omitempty"`
	}

	var sessions []sessionRow
	for rows.Next() {
		var s sessionRow
		if err := rows.Scan(
			&s.ID, &s.OrganizationID, &s.ProjectID, &s.UserID, &s.Type, &s.Status,
			&s.RiskThreshold, &s.TrustScore, &s.RiskScore,
			&s.CreatedAt, &s.CompletedAt,
			&s.Modules, &s.Recommendation, &s.TopReason,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "query_failed", "message": err.Error()})
			return
		}
		sessions = append(sessions, s)
	}

	if sessions == nil {
		sessions = []sessionRow{}
	}

	filtered := len(sessions)
	var active, botN, agentN, deepfakeN, scored, low, moderate, high, critical int
	countQuery := `SELECT COUNT(*) FROM sessions
		WHERE organization_id = $1 AND ($2 = '' OR project_id = $2)`
	countParams := []interface{}{orgID, projectID}
	if statusFilter != "" {
		countQuery += " AND status = $3"
		countParams = append(countParams, statusFilter)
	}
	_ = h.db.QueryRow(c.Request.Context(), `
		`+countQuery, countParams...,
	).Scan(&filtered)
	_ = h.db.QueryRow(c.Request.Context(), `
		SELECT
			COUNT(*) FILTER (WHERE status = 'active'),
			COUNT(*) FILTER (WHERE 'bot' = ANY(modules) OR type = 'user_verification'),
			COUNT(*) FILTER (WHERE 'agent' = ANY(modules) OR type = 'agent'),
			COUNT(*) FILTER (WHERE 'deepfake' = ANY(modules) OR type IN ('interview', 'verification')),
			COUNT(*) FILTER (WHERE trust_score IS NOT NULL),
			COUNT(*) FILTER (WHERE risk_score IS NOT NULL AND risk_score < 30),
			COUNT(*) FILTER (WHERE risk_score >= 30 AND risk_score < 60),
			COUNT(*) FILTER (WHERE risk_score >= 60 AND risk_score < 80),
			COUNT(*) FILTER (WHERE risk_score >= 80)
		FROM sessions
		WHERE organization_id = $1 AND ($2 = '' OR project_id = $2)`,
		orgID, projectID,
	).Scan(&active, &botN, &agentN, &deepfakeN, &scored, &low, &moderate, &high, &critical)

	c.JSON(http.StatusOK, gin.H{
		"sessions": sessions,
		"count":    filtered,
		"active":   active,
		"scored":   scored,
		"shields": gin.H{
			"bot":      botN,
			"agent":    agentN,
			"deepfake": deepfakeN,
		},
		"risk_buckets": gin.H{
			"low":      low,
			"moderate": moderate,
			"high":     high,
			"critical": critical,
		},
	})
}

// CreateSession POST /v1/sessions
func (h *SessionHandler) CreateSession(c *gin.Context) {
	orgID := middleware.GetOrgID(c)

	var req struct {
		Type          string                 `json:"type" binding:"required"`
		ProjectID     string                 `json:"project_id"`
		UserID        string                 `json:"user_id"`
		Modules       []string               `json:"modules"`
		RiskThreshold int                    `json:"risk_threshold"`
		Metadata      map[string]interface{} `json:"metadata"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}

	projectID := middleware.GetProjectID(c)
	if middleware.GetKeyType(c) == "jwt" && req.ProjectID != "" {
		var exists bool
		if err := h.db.QueryRow(c.Request.Context(),
			`SELECT EXISTS(SELECT 1 FROM projects WHERE id = $1 AND organization_id = $2)`,
			req.ProjectID, orgID,
		).Scan(&exists); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "project_lookup_failed", "message": err.Error()})
			return
		}
		if !exists {
			c.JSON(http.StatusNotFound, gin.H{"error": "project_not_found"})
			return
		}
		projectID = req.ProjectID
	} else if req.ProjectID != "" && req.ProjectID != projectID {
		c.JSON(http.StatusForbidden, gin.H{"error": "project_key_mismatch"})
		return
	}

	sess, err := h.sessionSvc.Create(c.Request.Context(), session.CreateSessionInput{
		OrganizationID: orgID,
		ProjectID:      projectID,
		UserID:         req.UserID,
		Type:           domain.SessionType(req.Type),
		Modules:        req.Modules,
		RiskThreshold:  req.RiskThreshold,
		Metadata:       req.Metadata,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "session_creation_failed", "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, sess)
}

// GetSession GET /v1/sessions/:id
func (h *SessionHandler) GetSession(c *gin.Context) {
	sessionID := c.Param("id")

	sess, err := h.sessionSvc.Get(c.Request.Context(), sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "session_not_found", "message": err.Error()})
		return
	}
	if !middleware.SessionScopeAllowed(c, sess.OrganizationID, sess.ProjectID) {
		c.JSON(http.StatusNotFound, gin.H{"error": "session_not_found"})
		return
	}

	c.JSON(http.StatusOK, sess)
}

// ListSessionEvents GET /v1/sessions/:id/events
func (h *SessionHandler) ListSessionEvents(c *gin.Context) {
	sessionID := c.Param("id")
	sess, err := h.sessionSvc.Get(c.Request.Context(), sessionID)
	if err != nil || !middleware.SessionScopeAllowed(c, sess.OrganizationID, sess.ProjectID) {
		c.JSON(http.StatusNotFound, gin.H{"error": "session_not_found"})
		return
	}
	rows, err := h.eventsSvc.GetBySession(c.Request.Context(), sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "events_failed", "message": err.Error()})
		return
	}
	out := make([]events.SignalRow, 0, len(rows))
	for _, ev := range rows {
		data := events.PublicData(ev.Data)
		out = append(out, events.SignalRow{
			ID:        ev.ID,
			SessionID: ev.SessionID,
			Type:      string(ev.Type),
			Timestamp: ev.Timestamp.UTC().Format("2006-01-02T15:04:05Z07:00"),
			Summary:   events.Summarize(string(ev.Type), data),
			Data:      data,
		})
	}
	c.JSON(http.StatusOK, gin.H{"events": out, "count": len(out)})
}

// IssueLivenessChallenge POST /v1/sessions/:id/liveness/challenge
func (h *SessionHandler) IssueLivenessChallenge(c *gin.Context) {
	sessionID := c.Param("id")

	sess, err := h.sessionSvc.Get(c.Request.Context(), sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "session_not_found"})
		return
	}
	if !middleware.SessionScopeAllowed(c, sess.OrganizationID, sess.ProjectID) {
		c.JSON(http.StatusNotFound, gin.H{"error": "session_not_found"})
		return
	}
	if h.challenges == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "challenge_unavailable"})
		return
	}

	var req struct {
		Count int `json:"count"`
	}
	_ = c.ShouldBindJSON(&req)

	challenges, err := h.challenges.Issue(c.Request.Context(), sessionID, req.Count)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "challenge_issue_failed", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"session_id":  sessionID,
		"challenges":  challenges,
		"ttl_seconds": 120,
	})
}

// IssuePasskeyChallenge POST /v1/sessions/:id/passkey/challenge
func (h *SessionHandler) IssuePasskeyChallenge(c *gin.Context) {
	sessionID := c.Param("id")

	sess, err := h.sessionSvc.Get(c.Request.Context(), sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "session_not_found"})
		return
	}
	if !middleware.SessionScopeAllowed(c, sess.OrganizationID, sess.ProjectID) {
		c.JSON(http.StatusNotFound, gin.H{"error": "session_not_found"})
		return
	}
	if h.challenges == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "challenge_unavailable"})
		return
	}

	ch, err := h.challenges.IssuePasskey(c.Request.Context(), sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "challenge_issue_failed", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"session_id":   sessionID,
		"challenge_id": ch.ChallengeID,
		"challenge":    ch.Nonce,
		"ttl_seconds":  120,
	})
}

// IssueBotChallenge POST /v1/sessions/:id/bot/challenge
func (h *SessionHandler) IssueBotChallenge(c *gin.Context) {
	sessionID := c.Param("id")

	sess, err := h.sessionSvc.Get(c.Request.Context(), sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "session_not_found"})
		return
	}
	if !middleware.SessionScopeAllowed(c, sess.OrganizationID, sess.ProjectID) {
		c.JSON(http.StatusNotFound, gin.H{"error": "session_not_found"})
		return
	}
	if h.challenges == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "challenge_unavailable"})
		return
	}
	ch, err := h.challenges.IssueBotShape(c.Request.Context(), sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "challenge_issue_failed", "message": err.Error()})
		return
	}
	shape := ""
	if len(ch.Action) > 4 {
		shape = ch.Action[4:]
	}
	c.JSON(http.StatusOK, gin.H{
		"session_id":   sessionID,
		"challenge_id": ch.ChallengeID,
		"shape":        shape,
		"prompt":       "Click the " + shape,
		"ttl_seconds":  120,
	})
}

// ReviewSession POST /v1/sessions/:id/review
func (h *SessionHandler) ReviewSession(c *gin.Context) {
	sessionID := c.Param("id")
	var req struct {
		Label string `json:"label"`
		Note  string `json:"note"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request"})
		return
	}
	if req.Label != "false_positive" && req.Label != "confirmed" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "label must be false_positive or confirmed"})
		return
	}
	sess, err := h.sessionSvc.Get(c.Request.Context(), sessionID)
	if err != nil || !middleware.SessionScopeAllowed(c, sess.OrganizationID, sess.ProjectID) {
		c.JSON(http.StatusNotFound, gin.H{"error": "session_not_found"})
		return
	}
	if err := h.sessionSvc.SaveReview(c.Request.Context(), sessionID, req.Label, req.Note); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "review_failed", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"session_id": sessionID, "label": req.Label})
}

// ExportReviews GET /v1/reviews/export
func (h *SessionHandler) ExportReviews(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	rows, err := h.sessionSvc.ListReviews(c.Request.Context(), orgID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "reviews_failed", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"reviews": rows, "count": len(rows)})
}

// CompleteSession POST /v1/sessions/:id/complete
func (h *SessionHandler) CompleteSession(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	sessionID := c.Param("id")
	ctx := c.Request.Context()

	sess, err := h.sessionSvc.Get(ctx, sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "complete_failed", "message": err.Error()})
		return
	}
	if !middleware.SessionScopeAllowed(c, sess.OrganizationID, sess.ProjectID) {
		c.JSON(http.StatusNotFound, gin.H{"error": "session_not_found"})
		return
	}

	sess, err = h.sessionSvc.Complete(ctx, sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "complete_failed", "message": err.Error()})
		return
	}

	evts, _ := h.eventsSvc.GetBySession(ctx, sessionID)
	result := h.evaluator.Run(ctx, orgID, sess, evts, sess.Modules)

	topReason := ""
	if len(result.Reasons) > 0 {
		topReason = result.Reasons[0]
	}
	_ = h.sessionSvc.SaveDecision(ctx, sessionID, string(result.Recommendation), topReason, &result.TrustScore, &result.RiskScore)
	if h.evaluator.Reputation != nil && sess.UserID != "" {
		_ = h.evaluator.Reputation.AdjustAfterSession(ctx, sess.UserID, result.TrustScore.Score, result.RiskScore.Score)
	}

	h.webhookSvc.Dispatch(ctx, orgID, "session.completed", map[string]interface{}{
		"session_id":        sessionID,
		"trust_score":       result.TrustScore.Score,
		"risk_score":        result.RiskScore.Score,
		"human_probability": result.HumanProbability,
		"recommendation":    result.Recommendation,
	})

	c.JSON(http.StatusOK, result)
}
