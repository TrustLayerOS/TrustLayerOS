package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/trustlayer/trustlayeros/internal/api/middleware"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/engine/evaluate"
	"github.com/trustlayer/trustlayeros/internal/events"
	"github.com/trustlayer/trustlayeros/internal/session"
)

// StreamHandler provides Server-Sent Events for real-time score updates.
type StreamHandler struct {
	sessionSvc *session.Service
	eventsSvc  *events.Service
	evaluator  *evaluate.Service
}

func NewStreamHandler(
	sessionSvc *session.Service,
	eventsSvc *events.Service,
	evaluator *evaluate.Service,
) *StreamHandler {
	return &StreamHandler{
		sessionSvc: sessionSvc,
		eventsSvc:  eventsSvc,
		evaluator:  evaluator,
	}
}

// StreamSession GET /v1/sessions/:id/stream
func (h *StreamHandler) StreamSession(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	sessionID := c.Param("id")
	ctx := c.Request.Context()

	sess, err := h.sessionSvc.Get(ctx, sessionID)
	if err != nil || !middleware.SessionScopeAllowed(c, sess.OrganizationID, sess.ProjectID) {
		c.JSON(http.StatusNotFound, gin.H{"error": "session_not_found"})
		return
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "streaming_not_supported"})
		return
	}

	h.sendUpdate(c, flusher, orgID, sess)

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sess, err = h.sessionSvc.Get(ctx, sessionID)
			if err != nil {
				sendSSEEvent(c, flusher, "error", `{"error":"session_not_found"}`)
				return
			}
			if !middleware.SessionScopeAllowed(c, sess.OrganizationID, sess.ProjectID) {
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
	result := h.evaluator.Run(ctx, orgID, sess, evts, sess.Modules)

	payload := map[string]interface{}{
		"session_id":        sess.ID,
		"human_probability": result.HumanProbability,
		"deepfake_risk":     result.DeepfakeRisk,
		"integrity_score":   result.IntegrityScore,
		"trust_score":       result.TrustScore.Score,
		"risk_score":        result.RiskScore.Score,
		"trust_level":       result.TrustScore.Level,
		"risk_level":        result.RiskScore.Level,
		"recommendation":    result.Recommendation,
		"reasons":           result.Reasons,
		"event_count":       len(evts),
		"timestamp":         time.Now().UTC().Format(time.RFC3339),
	}

	data, _ := json.Marshal(payload)
	sendSSEEvent(c, flusher, "score_update", string(data))
}

func sendSSEEvent(c *gin.Context, flusher http.Flusher, event, data string) {
	fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event, data)
	flusher.Flush()
}
