package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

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

// StreamHandler provides Server-Sent Events for real-time score updates.
type StreamHandler struct {
	sessionSvc    *session.Service
	eventsSvc     *events.Service
	trustScorer   *trust.Scorer
	riskScorer    *risk.Scorer
	policyEngine  *policy.Engine
	reputationSvc *reputation.Service
}

func NewStreamHandler(
	sessionSvc *session.Service,
	eventsSvc *events.Service,
	trustScorer *trust.Scorer,
	riskScorer *risk.Scorer,
	policyEngine *policy.Engine,
	reputationSvc *reputation.Service,
) *StreamHandler {
	return &StreamHandler{
		sessionSvc:    sessionSvc,
		eventsSvc:     eventsSvc,
		trustScorer:   trustScorer,
		riskScorer:    riskScorer,
		policyEngine:  policyEngine,
		reputationSvc: reputationSvc,
	}
}

// StreamSession GET /v1/sessions/:id/stream
// Streams real-time trust/risk score updates via Server-Sent Events.
// The client receives an update whenever scores change, polling every 3 seconds.
func (h *StreamHandler) StreamSession(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	sessionID := c.Param("id")
	ctx := c.Request.Context()

	sess, err := h.sessionSvc.Get(ctx, sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "session_not_found"})
		return
	}

	// Set SSE headers
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no") // disable nginx buffering

	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "streaming_not_supported"})
		return
	}

	// Send initial snapshot immediately
	h.sendUpdate(c, flusher, orgID, sess)

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			// Client disconnected
			return

		case <-ticker.C:
			// Re-fetch session state
			sess, err = h.sessionSvc.Get(ctx, sessionID)
			if err != nil {
				sendSSEEvent(c, flusher, "error", `{"error":"session_not_found"}`)
				return
			}

			if sess.Status == domain.SessionStatusCompleted || sess.Status == domain.SessionStatusExpired {
				sendSSEEvent(c, flusher, "complete", `{"status":"`+string(sess.Status)+`"}`)
				return
			}

			h.sendUpdate(c, flusher, orgID, sess)
		}
	}
}

func (h *StreamHandler) sendUpdate(c *gin.Context, flusher http.Flusher, orgID string, sess *domain.Session) {
	ctx := c.Request.Context()
	evts, _ := h.eventsSvc.GetBySession(ctx, sess.ID)
	rep, _ := h.reputationSvc.Get(ctx, domain.ReputationEntityUser, sess.UserID)

	trustScore := h.trustScorer.Score(evts, rep)
	riskScore := h.riskScorer.Score(evts, rep)
	decision, _ := h.policyEngine.Evaluate(ctx, orgID, trustScore, riskScore)

	payload := map[string]interface{}{
		"session_id":     sess.ID,
		"trust_score":    trustScore.Score,
		"risk_score":     riskScore.Score,
		"trust_level":    trustScore.Level,
		"risk_level":     riskScore.Level,
		"recommendation": domainRecommendation(decision.Action),
		"event_count":    len(evts),
		"timestamp":      time.Now().UTC().Format(time.RFC3339),
	}

	data, _ := json.Marshal(payload)
	sendSSEEvent(c, flusher, "score_update", string(data))
}

func sendSSEEvent(c *gin.Context, flusher http.Flusher, event, data string) {
	fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event, data)
	flusher.Flush()
}
