package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/trustlayer/trustlayeros/internal/api/middleware"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/eventdata"
	"github.com/trustlayer/trustlayeros/internal/events"
	"github.com/trustlayer/trustlayeros/internal/mlclient"
)

// EventHandler handles trust event ingestion.
type EventHandler struct {
	eventsSvc *events.Service
	ml        *mlclient.Client
}

func NewEventHandler(eventsSvc *events.Service, mlServiceURL string) *EventHandler {
	return &EventHandler{eventsSvc: eventsSvc, ml: mlclient.New(mlServiceURL)}
}

// IngestEvent POST /v1/events
func (h *EventHandler) IngestEvent(c *gin.Context) {
	orgID := middleware.GetOrgID(c)

	var req struct {
		SessionID string                 `json:"session_id" binding:"required"`
		Type      string                 `json:"type" binding:"required"`
		Timestamp string                 `json:"timestamp"`
		Data      map[string]interface{} `json:"data"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}

	ts := time.Now().UTC()
	if req.Timestamp != "" {
		if parsed, err := time.Parse(time.RFC3339, req.Timestamp); err == nil {
			ts = parsed
		}
	}

	event := &domain.Event{
		ID:        "evt_" + uuid.New().String(),
		SessionID: req.SessionID,
		OrgID:     orgID,
		Type:      domain.EventType(req.Type),
		Timestamp: ts,
		Data:      req.Data,
	}

	h.scoreMedia(c, event)

	if err := h.eventsSvc.Ingest(c.Request.Context(), event); err != nil {
		if err == events.ErrConsentRequired {
			c.JSON(http.StatusForbidden, gin.H{"error": "consent_required", "message": "biometric events need consent"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "event_ingestion_failed", "message": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"event_id": event.ID,
		"accepted": true,
	})
}

// scoreMedia runs ONNX once, writes scores onto the event, then ingest drops raw AV.
func (h *EventHandler) scoreMedia(c *gin.Context, event *domain.Event) {
	if h.ml == nil || event.Data == nil {
		return
	}
	ctx := c.Request.Context()
	img, _ := eventdata.String(event.Data["image_b64"])
	wav, _ := eventdata.String(event.Data["audio_b64"])
	feats := eventdata.Floats(event.Data["ml_features"])
	switch event.Type {
	case domain.EventTypeFaceFrame:
		if resp, err := h.ml.Deepfake(ctx, mlclient.DeepfakeRequest{
			SessionID: event.SessionID, ImageB64: img, VideoFeatures: feats,
		}); err == nil && resp != nil {
			event.Data["deepfake_probability"] = resp.DeepfakeProbability
			event.Data["replay_risk"] = resp.ReplayRisk
			event.Data["ml_status"] = resp.Status
		}
	case domain.EventTypeLivenessPassed, domain.EventTypeLivenessFailed, domain.EventTypeLivenessStarted:
		ch, _ := eventdata.String(event.Data["challenge"])
		passed, _ := event.Data["passed_client"].(bool)
		motion, _ := event.Data["motion"].(map[string]interface{})
		if resp, err := h.ml.Liveness(ctx, mlclient.LivenessRequest{
			SessionID: event.SessionID, Challenge: ch, Motion: motion,
			PassedClient: passed, ImageB64: img, VideoFeatures: feats,
		}); err == nil && resp != nil {
			event.Data["liveness_score"] = resp.LivenessScore
			event.Data["liveness_passed"] = resp.Passed
			event.Data["replay_risk"] = resp.ReplayRisk
		}
	case domain.EventTypeVoiceLiveness, domain.EventTypeVoiceCloneRisk:
		if resp, err := h.ml.Voice(ctx, mlclient.VoiceRequest{
			SessionID: event.SessionID, AudioB64: wav, AudioFeatures: feats,
		}); err == nil && resp != nil {
			event.Data["clone_probability"] = resp.CloneProbability
			event.Data["voice_liveness"] = resp.LivenessProbability
		}
	}
}

// IngestBatch POST /v1/events/batch
func (h *EventHandler) IngestBatch(c *gin.Context) {
	orgID := middleware.GetOrgID(c)

	var req struct {
		Events []struct {
			SessionID string                 `json:"session_id"`
			Type      string                 `json:"type"`
			Timestamp string                 `json:"timestamp"`
			Data      map[string]interface{} `json:"data"`
		} `json:"events" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}

	if len(req.Events) > 100 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "batch_too_large",
			"message": "Maximum batch size is 100 events",
		})
		return
	}

	accepted := make([]string, 0, len(req.Events))
	for _, e := range req.Events {
		ts := time.Now().UTC()
		if e.Timestamp != "" {
			if parsed, err := time.Parse(time.RFC3339, e.Timestamp); err == nil {
				ts = parsed
			}
		}

		event := &domain.Event{
			ID:        "evt_" + uuid.New().String(),
			SessionID: e.SessionID,
			OrgID:     orgID,
			Type:      domain.EventType(e.Type),
			Timestamp: ts,
			Data:      e.Data,
		}

		h.scoreMedia(c, event)
		if err := h.eventsSvc.Ingest(c.Request.Context(), event); err == nil {
			accepted = append(accepted, event.ID)
		}
	}

	c.JSON(http.StatusAccepted, gin.H{
		"accepted_count": len(accepted),
		"event_ids":      accepted,
	})
}
