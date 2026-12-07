package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/trustlayer/trustlayeros/internal/api/middleware"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/eventdata"
	"github.com/trustlayer/trustlayeros/internal/events"
	"github.com/trustlayer/trustlayeros/internal/mlclient"
	"github.com/trustlayer/trustlayeros/internal/modules/deepfake"
	"github.com/trustlayer/trustlayeros/internal/security"
)

// EventHandler handles trust event ingestion.
type EventHandler struct {
	eventsSvc  *events.Service
	ml         *mlclient.Client
	challenges *security.ChallengeIssuer
}

func NewEventHandler(eventsSvc *events.Service, ml *mlclient.Client) *EventHandler {
	return &EventHandler{eventsSvc: eventsSvc, ml: ml}
}

// WithChallenges wires server-issued liveness challenge verification.
func (h *EventHandler) WithChallenges(ch *security.ChallengeIssuer) *EventHandler {
	h.challenges = ch
	return h
}

// ListSignals GET /v1/events. Org signal log without raw media.
func (h *EventHandler) ListSignals(c *gin.Context) {
	orgID := middleware.GetOrgID(c)
	projectID := c.Query("project_id")
	if middleware.GetKeyType(c) != "jwt" && middleware.GetProjectID(c) != "" {
		if projectID != "" && projectID != middleware.GetProjectID(c) {
			c.JSON(http.StatusForbidden, gin.H{"error": "project_key_mismatch"})
			return
		}
		projectID = middleware.GetProjectID(c)
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "80"))
	rows, err := h.eventsSvc.ListForOrg(c.Request.Context(), orgID, projectID, c.Query("type"), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "events_failed", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"events": rows, "count": len(rows)})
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
			if err := security.ValidateTimestamp(parsed, 5*time.Minute); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_timestamp", "message": err.Error()})
				return
			}
			ts = parsed
		}
	}

	event := &domain.Event{
		ID:        "evt_" + uuid.New().String(),
		SessionID: req.SessionID,
		OrgID:     orgID,
		ProjectID: middleware.GetProjectID(c),
		Type:      domain.EventType(req.Type),
		Timestamp: ts,
		Data:      req.Data,
	}
	if event.Data == nil {
		event.Data = map[string]interface{}{}
	}

	events.StripClientAuthScores(event.Data)
	if err := h.bindChallenge(c, event); err != nil {
		status := http.StatusBadRequest
		if err == events.ErrChallengeInvalid {
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{"error": err.Error(), "message": "server-issued challenge_id required for liveness events"})
		return
	}

	h.scoreMedia(c, event)

	if err := h.eventsSvc.Ingest(c.Request.Context(), event); err != nil {
		switch {
		case err == events.ErrConsentRequired:
			c.JSON(http.StatusForbidden, gin.H{"error": "consent_required", "message": "biometric events need consent"})
		case err == events.ErrSessionNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "session_not_found"})
		case err == events.ErrSessionOrgMismatch:
			c.JSON(http.StatusForbidden, gin.H{"error": "session_org_mismatch"})
		case err == events.ErrSessionProjectMismatch:
			c.JSON(http.StatusForbidden, gin.H{"error": "session_project_mismatch"})
		case err == events.ErrChallengeRequired, err == events.ErrChallengeInvalid:
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case strings.Contains(err.Error(), "consent_lookup_failed"):
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "consent_lookup_failed", "message": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "event_ingestion_failed", "message": err.Error()})
		}
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"event_id": event.ID,
		"accepted": true,
	})
}

func (h *EventHandler) bindChallenge(c *gin.Context, event *domain.Event) error {
	if event.Type == domain.EventTypePasskeyVerified {
		return h.bindPasskey(c, event)
	}
	if event.Type == domain.EventTypeBotChallengePassed || event.Type == domain.EventTypeBotChallengeFailed {
		return h.bindBotChallenge(c, event)
	}
	switch event.Type {
	case domain.EventTypeLivenessPassed, domain.EventTypeLivenessFailed:
	default:
		return nil
	}
	if h.challenges == nil {
		if event.Type == domain.EventTypeLivenessPassed {
			if motion, _ := event.Data["motion"].(map[string]interface{}); motion == nil || len(motion) == 0 {
				return events.ErrChallengeRequired
			}
		}
		return nil
	}
	cid, _ := event.Data["challenge_id"].(string)
	if cid == "" {
		return events.ErrChallengeRequired
	}
	ch, err := h.challenges.Consume(c.Request.Context(), event.SessionID, cid)
	if err != nil {
		return events.ErrChallengeInvalid
	}
	event.Data["challenge"] = ch.Action
	event.Data["challenge_nonce"] = ch.Nonce
	event.Data["challenge_bound"] = true
	if ch.Action == "passkey" {
		return events.ErrChallengeInvalid
	}
	if ch.Digits != "" {
		event.Data["expected_digits"] = ch.Digits
		if motion, ok := event.Data["motion"].(map[string]interface{}); ok && motion != nil {
			motion["expected_digits"] = ch.Digits
		} else {
			event.Data["motion"] = map[string]interface{}{"expected_digits": ch.Digits}
		}
	}
	return nil
}

func (h *EventHandler) bindPasskey(c *gin.Context, event *domain.Event) error {
	if h.challenges == nil {
		return events.ErrChallengeRequired
	}
	if event.Data == nil {
		event.Data = map[string]interface{}{}
	}
	cid, _ := event.Data["challenge_id"].(string)
	if cid == "" {
		return events.ErrChallengeRequired
	}
	ch, err := h.challenges.Consume(c.Request.Context(), event.SessionID, cid)
	if err != nil || ch.Action != "passkey" {
		return events.ErrChallengeInvalid
	}
	event.Data["challenge_bound"] = true
	event.Data["server_scored"] = true
	return nil
}

func (h *EventHandler) bindBotChallenge(c *gin.Context, event *domain.Event) error {
	if h.challenges == nil {
		return events.ErrChallengeRequired
	}
	if event.Data == nil {
		event.Data = map[string]interface{}{}
	}
	cid, _ := event.Data["challenge_id"].(string)
	if cid == "" {
		return events.ErrChallengeRequired
	}
	ch, err := h.challenges.Consume(c.Request.Context(), event.SessionID, cid)
	if err != nil || !strings.HasPrefix(ch.Action, "bot:") {
		return events.ErrChallengeInvalid
	}
	expected := strings.TrimPrefix(ch.Action, "bot:")
	selected, _ := event.Data["selected"].(string)
	passed := selected == expected && expected != ""
	event.Data["challenge_bound"] = true
	event.Data["server_scored"] = true
	event.Data["challenge_passed"] = passed
	event.Data["expected_shape"] = expected
	if !passed {
		event.Type = domain.EventTypeBotChallengeFailed
	}
	return nil
}

// scoreMedia runs ONNX once, writes server scores onto the event, then ingest drops raw AV.
func (h *EventHandler) scoreMedia(c *gin.Context, event *domain.Event) {
	if event == nil || event.Data == nil {
		return
	}
	deepfake.AnnotateSpeaker(event)
	if h.ml == nil {
		return
	}
	ctx := c.Request.Context()
	img, _ := eventdata.String(event.Data["image_b64"])
	wav, _ := eventdata.String(event.Data["audio_b64"])
	feats := eventdata.Floats(event.Data["ml_features"])
	scored := false
	mlAttempted := false
	switch event.Type {
	case domain.EventTypeFaceFrame:
		mlAttempted = true
		if resp, err := h.ml.Deepfake(ctx, mlclient.DeepfakeRequest{
			SessionID: event.SessionID, ImageB64: img, VideoFeatures: feats,
		}); err == nil && resp != nil {
			event.Data["deepfake_probability"] = resp.DeepfakeProbability
			event.Data["replay_risk"] = resp.ReplayRisk
			event.Data["ml_status"] = resp.Status
			if resp.Implementation != "" {
				event.Data["ml_implementation"] = resp.Implementation
			}
			scored = true
		} else if err != nil {
			event.Data["ml_status"] = "unavailable"
			event.Data["ml_error"] = err.Error()
		}
	case domain.EventTypeLivenessPassed, domain.EventTypeLivenessFailed, domain.EventTypeLivenessStarted:
		mlAttempted = true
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
			scored = true
		} else if err != nil {
			event.Data["ml_status"] = "unavailable"
			event.Data["ml_error"] = err.Error()
		}
	case domain.EventTypeVoiceLiveness, domain.EventTypeVoiceCloneRisk, domain.EventTypeSpeakerReference:
		mlAttempted = true
		pcm := eventdata.Floats(event.Data["audio_pcm"])
		sr := 0
		if n, ok := eventdata.Float(event.Data["sample_rate"]); ok {
			sr = int(n)
		}
		if resp, err := h.ml.Voice(ctx, mlclient.VoiceRequest{
			SessionID: event.SessionID, AudioB64: wav, AudioFeatures: feats, AudioPCM: pcm, SampleRate: sr,
		}); err == nil && resp != nil {
			if event.Type != domain.EventTypeSpeakerReference {
				event.Data["clone_probability"] = resp.CloneProbability
				event.Data["voice_liveness"] = resp.LivenessProbability
				if resp.Implementation != "" {
					event.Data["ml_implementation"] = resp.Implementation
				}
				scored = true
			}
			if len(resp.SpeakerEmbedding) >= 8 {
				event.Data["speaker_embedding"] = resp.SpeakerEmbedding
				event.Data["speaker_impl"] = resp.SpeakerImpl
			}
		} else if err != nil {
			event.Data["ml_status"] = "unavailable"
			event.Data["ml_error"] = err.Error()
		}
	}
	if scored {
		event.Data["server_scored"] = true
	} else if mlAttempted {
		// Visible to evaluate / partners: media was posted but ONNX did not annotate.
		if _, ok := event.Data["ml_status"]; !ok {
			event.Data["ml_status"] = "unscored"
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
	failures := make([]gin.H, 0)
	for i, e := range req.Events {
		ts := time.Now().UTC()
		if e.Timestamp != "" {
			if parsed, err := time.Parse(time.RFC3339, e.Timestamp); err == nil {
				if err := security.ValidateTimestamp(parsed, 5*time.Minute); err != nil {
					failures = append(failures, gin.H{"index": i, "error": "invalid_timestamp", "message": err.Error()})
					continue
				}
				ts = parsed
			}
		}

		event := &domain.Event{
			ID:        "evt_" + uuid.New().String(),
			SessionID: e.SessionID,
			OrgID:     orgID,
			ProjectID: middleware.GetProjectID(c),
			Type:      domain.EventType(e.Type),
			Timestamp: ts,
			Data:      e.Data,
		}
		if event.Data == nil {
			event.Data = map[string]interface{}{}
		}

		events.StripClientAuthScores(event.Data)
		if err := h.bindChallenge(c, event); err != nil {
			failures = append(failures, gin.H{"index": i, "error": err.Error()})
			continue
		}

		h.scoreMedia(c, event)
		if err := h.eventsSvc.Ingest(c.Request.Context(), event); err != nil {
			failures = append(failures, gin.H{"index": i, "error": err.Error()})
			continue
		}
		accepted = append(accepted, event.ID)
	}

	c.JSON(http.StatusAccepted, gin.H{
		"accepted_count": len(accepted),
		"event_ids":      accepted,
		"failures":       failures,
	})
}
