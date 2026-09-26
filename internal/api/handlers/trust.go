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
)

// TrustHandler handles trust and risk score endpoints.
type TrustHandler struct {
	sessionSvc    *session.Service
	eventsSvc     *events.Service
	trustScorer   *trust.Scorer
	riskScorer    *risk.Scorer
	reputationSvc *reputation.Service
	evaluator     *evaluate.Service
}

func NewTrustHandler(
	sessionSvc *session.Service,
	eventsSvc *events.Service,
	trustScorer *trust.Scorer,
	riskScorer *risk.Scorer,
	reputationSvc *reputation.Service,
	evaluator *evaluate.Service,
) *TrustHandler {
	return &TrustHandler{
		sessionSvc:    sessionSvc,
		eventsSvc:     eventsSvc,
		trustScorer:   trustScorer,
		riskScorer:    riskScorer,
		reputationSvc: reputationSvc,
		evaluator:     evaluator,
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
	result := h.evaluator.Run(ctx, orgID, sess, evts, req.Modules)

	topReason := ""
	if len(result.Reasons) > 0 {
		topReason = result.Reasons[0]
	}
	_ = h.sessionSvc.SaveDecision(ctx, req.SessionID, string(result.Recommendation), topReason, &result.TrustScore, &result.RiskScore)

	c.JSON(http.StatusOK, result)
}
