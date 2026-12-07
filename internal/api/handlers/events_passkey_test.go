package handlers

import (
	"testing"

	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/events"
)

func TestPasskeyEventsAreRejectedWithoutWebAuthnVerification(t *testing.T) {
	handler := &EventHandler{}
	event := &domain.Event{
		Type: domain.EventTypePasskeyVerified,
		Data: map[string]interface{}{"challenge_id": "client-supplied"},
	}

	err := handler.bindChallenge(nil, event)
	if err != events.ErrPasskeyUnsupported {
		t.Fatalf("expected passkey verification to be unsupported, got %v", err)
	}
	if _, ok := event.Data["challenge_bound"]; ok {
		t.Fatal("unsupported passkey event must not become challenge-bound")
	}
	if _, ok := event.Data["server_scored"]; ok {
		t.Fatal("unsupported passkey event must not become server-scored")
	}
}
