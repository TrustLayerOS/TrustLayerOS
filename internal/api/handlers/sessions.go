package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/trustlayer/trustlayeros/internal/api/middleware"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/engine/policy"
	"github.com/trustlayer/trustlayeros/internal/engine/risk"
	"github.com/trustlayer/trustlayeros/internal/engine/trust"
	"github.com/trustlayer/trustlayeros/internal/events"
	"github.com/trustlayer/trustlayeros/internal/reputation"
	"github.com/trustlayer/trustlayeros/internal/session"
	"github.com/trustlayer/trustlayeros/internal/webhook"
)

// SessionHandler handles session lifecycle endpoints.
type SessionHandler struct {
	sessionSvc    *session.Service
	eventsSvc     *events.Service
	trustScorer   *trust.Scorer
	riskScorer    *risk.Scorer
	policyEngine  *policy.Engine
	reputationSvc *reputation.Service
	webhookSvc    *webhook.Service
	db            *pgxpool.Pool
}

func NewSessionHandler(
	sessionSvc *session.Service,
	eventsSvc *events.Service,
	trustScorer *trust.Scorer,
	riskScorer *risk.Scorer,
	policyEngine *policy.Engine,
	reputationSvc *reputation.Service,
	webhookSvc *webhook.Service,
	db *pgxpool.Pool,
) *SessionHandler {
	return &SessionHandler{
		sessionSvc:    sessionSvc,
		eventsSvc:     eventsSvc,
		trustScorer:   trustScorer,
		riskScorer:    riskScorer,
		policyEngine:  policyEngine,
		reputationSvc: reputationSvc,
		webhookSvc:    webhookSvc,
		db:            db,
	}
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

	baseQuery := `SELECT id, organization_id, user_id, type, status,
	              risk_threshold, trust_score, risk_score, created_at, completed_at
	              FROM sessions WHERE organization_id = $1`
	args := []interface{}{orgID}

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
		ID             string   `json:"id"`
		OrganizationID string   `json:"organization_id"`
		UserID         *string  `json:"user_id,omitempty"`
		Type           string   `json:"type"`
		Status         string   `json:"status"`
		RiskThreshold  int      `json:"risk_threshold"`
		TrustScore     *float64 `json:"trust_score,omitempty"`
		RiskScore      *float64 `json:"risk_score,omitempty"`
		CreatedAt      string   `json:"created_at"`
		CompletedAt    *string  `json:"completed_at,omitempty"`
	}

	var sessions []sessionRow
	for rows.Next() {
		var s sessionRow
		if err := rows.Scan(
			&s.ID, &s.OrganizationID, &s.UserID, &s.Type, &s.Status,
			&s.RiskThreshold, &s.TrustScore, &s.RiskScore,
			&s.CreatedAt, &s.CompletedAt,
		); err != nil {
			continue
		}
		sessions = append(sessions, s)
	}

	if sessions == nil {
		sessions = []sessionRow{}
	}
	c.JSON(http.StatusOK, gin.H{"sessions": sessions, "count": len(sessions)})
}

// CreateSession POST /v1/sessions
func (h *SessionHandler) CreateSession(c *gin.Context) {
	orgID := middleware.GetOrgID(c)

	var req struct {
		Type          string                 `json:"type" binding:"required"`
		UserID        string                 `json:"user_id"`
		Modules       []string               `json:"modules"`
		RiskThreshold int                    `json:"risk_threshold"`
		Metadata      map[string]interface{} `json:"metadata"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}

	sess, err := h.sessionSvc.Create(c.Request.Context(), session.CreateSessionInput{
		OrganizationID: orgID,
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

	c.JSON(http.StatusOK, sess)
}

// CompleteSession POST /v1/sessions/:id/complete
func (h *SessionHandler) CompleteSession(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	sessionID := c.Param("id")
	ctx := c.Request.Context()

	sess, err := h.sessionSvc.Complete(ctx, sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "complete_failed", "message": err.Error()})
		return
	}

	evts, _ := h.eventsSvc.GetBySession(ctx, sessionID)
	rep, _ := h.reputationSvc.Get(ctx, domain.ReputationEntityUser, sess.UserID)

	trustScore := h.trustScorer.Score(evts, rep)
	riskScore := h.riskScorer.Score(evts, rep)
	decision, _ := h.policyEngine.Evaluate(ctx, orgID, trustScore, riskScore)

	result := buildEvaluationResult(sess, trustScore, riskScore, decision)
	_ = h.sessionSvc.UpdateScores(ctx, sessionID, &trustScore, &riskScore)
	_ = h.reputationSvc.AdjustAfterSession(ctx, sess.UserID, trustScore.Score, riskScore.Score)

	h.webhookSvc.Dispatch(ctx, orgID, "session.completed", map[string]interface{}{
		"session_id":  sessionID,
		"trust_score": trustScore.Score,
		"risk_score":  riskScore.Score,
	})

	c.JSON(http.StatusOK, result)
}

func buildEvaluationResult(sess *domain.Session, ts domain.TrustScore, rs domain.RiskScore, decision domain.PolicyDecision) domain.EvaluationResult {
	rec := domainRecommendation(decision.Action)
	explanation := append([]string{}, ts.Reasons...)
	if len(rs.PrimaryFactors) > 0 {
		explanation = append(explanation, rs.PrimaryFactors...)
	}
	return domain.EvaluationResult{
		SessionID:      sess.ID,
		TrustScore:     ts,
		RiskScore:      rs,
		Recommendation: rec,
		Explanation:    explanation,
		PolicyActions:  []domain.PolicyAction{decision.Action},
	}
}

func domainRecommendation(action domain.PolicyAction) domain.Recommendation {
	switch action {
	case domain.PolicyActionBlock:
		return domain.RecommendationBlock
	case domain.PolicyActionVerify:
		return domain.RecommendationVerify
	case domain.PolicyActionReview:
		return domain.RecommendationReview
	case domain.PolicyActionAlert:
		return domain.RecommendationMonitor
	default:
		return domain.RecommendationAllow
	}
}
