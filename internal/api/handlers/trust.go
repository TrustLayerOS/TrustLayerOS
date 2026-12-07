package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/trustlayer/trustlayeros/internal/api/middleware"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/engine/evaluate"
	"github.com/trustlayer/trustlayeros/internal/engine/risk"
	"github.com/trustlayer/trustlayeros/internal/engine/trust"
	"github.com/trustlayer/trustlayeros/internal/events"
	"github.com/trustlayer/trustlayeros/internal/reputation"
	"github.com/trustlayer/trustlayeros/internal/session"
	"github.com/trustlayer/trustlayeros/internal/webhook"
)

// TrustHandler handles trust and risk score endpoints.
type TrustHandler struct {
	sessionSvc    *session.Service
	eventsSvc     *events.Service
	trustScorer   *trust.Scorer
	riskScorer    *risk.Scorer
	reputationSvc *reputation.Service
	evaluator     *evaluate.Service
	webhookSvc    *webhook.Service
}

func NewTrustHandler(
	sessionSvc *session.Service,
	eventsSvc *events.Service,
	trustScorer *trust.Scorer,
	riskScorer *risk.Scorer,
	reputationSvc *reputation.Service,
	evaluator *evaluate.Service,
	webhookSvc *webhook.Service,
) *TrustHandler {
	return &TrustHandler{
		sessionSvc:    sessionSvc,
		eventsSvc:     eventsSvc,
		trustScorer:   trustScorer,
		riskScorer:    riskScorer,
		reputationSvc: reputationSvc,
		evaluator:     evaluator,
		webhookSvc:    webhookSvc,
	}
}

// GetTrustScore GET /v1/trust/:session_id
func (h *TrustHandler) GetTrustScore(c *gin.Context) {
	sessionID := c.Param("session_id")
	ctx := c.Request.Context()

	sess, err := h.sessionSvc.Get(ctx, sessionID)
	if err != nil || !middleware.SessionScopeAllowed(c, sess.OrganizationID, sess.ProjectID) {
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
	if err != nil || !middleware.SessionScopeAllowed(c, sess.OrganizationID, sess.ProjectID) {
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
	if err != nil || !middleware.SessionScopeAllowed(c, sess.OrganizationID, sess.ProjectID) {
		c.JSON(http.StatusNotFound, gin.H{"error": "session_not_found"})
		return
	}

	evts, _ := h.eventsSvc.GetBySession(ctx, req.SessionID)
	result := h.evaluator.Run(ctx, orgID, sess, evts, req.Modules)

	topReason := ""
	if len(result.Reasons) > 0 {
		topReason = result.Reasons[0]
	}
	_ = h.sessionSvc.SaveDecision(ctx, req.SessionID, string(result.Recommendation), topReason, &result.TrustScore, &result.RiskScore)

	// Partners that score without closing the session still need a webhook.
	// Prefer POST /v1/sessions/:id/complete when the video check is finished
	// (also emits session.completed). Subscribe to evaluation.completed for
	// mid-flow / async evaluate-only integrations.
	if h.webhookSvc != nil {
		payload := map[string]interface{}{
			"session_id":        req.SessionID,
			"trust_score":       result.TrustScore.Score,
			"risk_score":        result.RiskScore.Score,
			"human_probability": result.HumanProbability,
			"deepfake_risk":     result.DeepfakeRisk,
			"recommendation":    result.Recommendation,
			"confidence":        result.Confidence,
			"reasons":           result.Reasons,
		}
		if result.Modules.Deepfake != nil && result.Modules.Deepfake.Implementation != "" {
			payload["deepfake_implementation"] = result.Modules.Deepfake.Implementation
		}
		h.webhookSvc.Dispatch(ctx, orgID, "evaluation.completed", payload)
	}

	c.JSON(http.StatusOK, result)
}
