package risk

import (
	"testing"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

func TestContentRiskKeepsMaxCloneWindow(t *testing.T) {
	events := []*domain.Event{
		{
			Type: domain.EventTypeVoiceCloneRisk,
			Data: map[string]interface{}{"clone_probability": 0.9},
		},
		{
			Type: domain.EventTypeVoiceLiveness,
			Data: map[string]interface{}{"clone_probability": 0.05},
		},
	}
	dims := NewScorer().extractDimensions(events, nil)
	// Baseline content 5, plus the max window 0.9 * 70.
	if dims.ContentRisk < 68 || dims.ContentRisk > 69 {
		t.Fatalf("content risk %v should follow the 0.9 window", dims.ContentRisk)
	}
}
