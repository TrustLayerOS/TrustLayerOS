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
)

// TrustHandler handles trust and risk score endpoints.
type TrustHandler struct {
	sessionSvc    *session.Service
	eventsSvc     *events.Service
	trustScorer   *trust.Scorer
	riskScorer    *risk.Scorer
	policyEngine  *policy.Engine
	reputationSvc *reputation.Service
}

func NewTrustHandler(
	sessionSvc *session.Service,
	eventsSvc *events.Service,
	trustScorer *trust.Scorer,
	riskScorer *risk.Scorer,
	policyEngine *policy.Engine,
	reputationSvc *reputation.Service,
) *TrustHandler {
	return &TrustHandler{
		sessionSvc:    sessionSvc,
		eventsSvc:     eventsSvc,
		trustScorer:   trustScorer,
		riskScorer:    riskScorer,
		policyEngine:  policyEngine,
		reputationSvc: reputationSvc,
	}
}

// GetTrustScore GET /v1/trust/:session_id
func (h *TrustHandler) GetTrustScore(c *gin.Context) {
	sessionID := c.Param("session_id")
	ctx := c.Request.Context()

	sess, err := h.sessionSvc.Get(ctx, sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "session_not_found"})
		return
	}

	evts, _ := h.eventsSvc.GetBySession(ctx, sessionID)
	rep, _ := h.reputationSvc.Get(ctx, domain.ReputationEntityUser, sess.UserID)
	score := h.trustScorer.Score(evts, rep)

	c.JSON(http.StatusOK, score)
}

// GetRiskScore GET /v1/risk/:session_id
func (h *TrustHandler) GetRiskScore(c *gin.Context) {
	sessionID := c.Param("session_id")
	ctx := c.Request.Context()

	sess, err := h.sessionSvc.Get(ctx, sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "session_not_found"})
		return
	}

	evts, _ := h.eventsSvc.GetBySession(ctx, sessionID)
	rep, _ := h.reputationSvc.Get(ctx, domain.ReputationEntityUser, sess.UserID)
	score := h.riskScorer.Score(evts, rep)

	c.JSON(http.StatusOK, score)
}

// Evaluate POST /v1/evaluate
func (h *TrustHandler) Evaluate(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	ctx := c.Request.Context()

	var req struct {
		SessionID string   `json:"session_id" binding:"required"`
		Modules   []string `json:"modules"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}

	sess, err := h.sessionSvc.Get(ctx, req.SessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "session_not_found"})
		return
	}

	evts, _ := h.eventsSvc.GetBySession(ctx, req.SessionID)
	rep, _ := h.reputationSvc.Get(ctx, domain.ReputationEntityUser, sess.UserID)

	trustScore := h.trustScorer.Score(evts, rep)
	riskScore := h.riskScorer.Score(evts, rep)
	decision, _ := h.policyEngine.Evaluate(ctx, orgID, trustScore, riskScore)

	// Update scores in DB
	_ = h.sessionSvc.UpdateScores(ctx, req.SessionID, &trustScore, &riskScore)

	result := buildEvaluationResult(sess, trustScore, riskScore, decision)
	c.JSON(http.StatusOK, result)
}
