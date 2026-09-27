package deepfake

import (
	"context"
	"testing"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

func TestCallKeepsMaxCloneAcrossWindows(t *testing.T) {
	events := []*domain.Event{
		{
			Type: domain.EventTypeVoiceCloneRisk,
			Data: map[string]interface{}{
				"server_scored":     true,
				"clone_probability": 0.91,
			},
		},
		{
			Type: domain.EventTypeVoiceLiveness,
			Data: map[string]interface{}{
				"server_scored":     true,
				"clone_probability": 0.04,
			},
		},
	}
	got := Evaluate(context.Background(), &domain.Session{ID: "call"}, events, nil)
	if got.VoiceCloneRisk < 0.9 {
		t.Fatalf("quiet window erased the clone score: %v", got.VoiceCloneRisk)
	}
	// Policy reads deepfake_risk, which follows the same max.
	if got.DeepfakeProbability < 0.8 {
		t.Fatalf("policy risk did not keep the max window: %v", got.DeepfakeProbability)
	}
}
