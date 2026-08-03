package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/trustlayer/trustlayeros/internal/api/middleware"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/events"
)

// EventHandler handles trust event ingestion.
type EventHandler struct {
	eventsSvc *events.Service
}

func NewEventHandler(eventsSvc *events.Service) *EventHandler {
	return &EventHandler{eventsSvc: eventsSvc}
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

	if err := h.eventsSvc.Ingest(c.Request.Context(), event); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "event_ingestion_failed", "message": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"event_id": event.ID,
		"accepted": true,
	})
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

		if err := h.eventsSvc.Ingest(c.Request.Context(), event); err == nil {
			accepted = append(accepted, event.ID)
		}
	}

	c.JSON(http.StatusAccepted, gin.H{
		"accepted_count": len(accepted),
		"event_ids":      accepted,
	})
}
