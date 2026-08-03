package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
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
}

func NewSessionHandler(
	sessionSvc *session.Service,
	eventsSvc *events.Service,
	trustScorer *trust.Scorer,
	riskScorer *risk.Scorer,
	policyEngine *policy.Engine,
	reputationSvc *reputation.Service,
	webhookSvc *webhook.Service,
) *SessionHandler {
	return &SessionHandler{
		sessionSvc:    sessionSvc,
		eventsSvc:     eventsSvc,
		trustScorer:   trustScorer,
		riskScorer:    riskScorer,
		policyEngine:  policyEngine,
		reputationSvc: reputationSvc,
		webhookSvc:    webhookSvc,
	}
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

	// Compute final evaluation
	evts, _ := h.eventsSvc.GetBySession(ctx, sessionID)
	rep, _ := h.reputationSvc.Get(ctx, domain.ReputationEntityUser, sess.UserID)

	trustScore := h.trustScorer.Score(evts, rep)
	riskScore := h.riskScorer.Score(evts, rep)
	decision, _ := h.policyEngine.Evaluate(ctx, orgID, trustScore, riskScore)

	result := buildEvaluationResult(sess, trustScore, riskScore, decision)

	// Update session scores
	_ = h.sessionSvc.UpdateScores(ctx, sessionID, &trustScore, &riskScore)

	// Adjust reputation
	_ = h.reputationSvc.AdjustAfterSession(ctx, sess.UserID, trustScore.Score, riskScore.Score)

	// Dispatch webhook
	h.webhookSvc.Dispatch(ctx, orgID, "session.completed", map[string]interface{}{
		"session_id":  sessionID,
		"trust_score": trustScore.Score,
		"risk_score":  riskScore.Score,
	})

	c.JSON(http.StatusOK, result)
}

func buildEvaluationResult(sess *domain.Session, trust domain.TrustScore, risk domain.RiskScore, decision domain.PolicyDecision) domain.EvaluationResult {
	rec := domainRecommendation(decision.Action)
	explanation := trust.Reasons

	if len(risk.PrimaryFactors) > 0 {
		explanation = append(explanation, risk.PrimaryFactors...)
	}

	return domain.EvaluationResult{
		SessionID:      sess.ID,
		TrustScore:     trust,
		RiskScore:      risk,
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
