package deepfake

import (
	"testing"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

func TestTemporalRiskFrozenAndJump(t *testing.T) {
	delta := 0.0
	got := temporalRisk([]float64{0.1, 0.1}, &delta)
	if got < 0.72 {
		t.Fatalf("frozen frames should raise temporal risk, got %v", got)
	}
	jump := temporalRisk([]float64{0.1, 0.9}, nil)
	if jump < 0.79 {
		t.Fatalf("score jump got %v", jump)
	}
	if temporalRisk([]float64{0.2}, nil) != 0 {
		t.Fatal("one frame is not a sequence")
	}
}

func TestFrozenPhotoFromFlow(t *testing.T) {
	events := []*domain.Event{
		{Type: domain.EventTypeFaceFrame, Data: map[string]interface{}{"flow_energy": 0.2}},
		{Type: domain.EventTypeFaceFrame, Data: map[string]interface{}{"flow_energy": 0.005}},
	}
	got := Evaluate(nil, nil, events, nil)
	if got.TemporalRisk < 0.72 || !containsReason(got.Reasons, "frozen_photo") {
		t.Fatalf("temporal %v reasons %v", got.TemporalRisk, got.Reasons)
	}
}

func TestAvSyncWhenMouthIsStill(t *testing.T) {
	events := []*domain.Event{
		{Type: domain.EventTypeFaceFrame, Data: map[string]interface{}{"mouth_energy": 0.01}},
		{Type: domain.EventTypeVoiceLiveness, Data: map[string]interface{}{"audio_energy": 0.4, "consent": true}},
	}
	got := Evaluate(nil, nil, events, nil)
	if got.AvSyncRisk < 0.9 || !containsReason(got.Reasons, "av_sync") {
		t.Fatalf("av %v reasons %v", got.AvSyncRisk, got.Reasons)
	}
	if got.DeepfakeProbability < 0.6 {
		t.Fatalf("policy uses deepfake_risk, got %v", got.DeepfakeProbability)
	}
}

func TestLipSyncIsAHeuristic(t *testing.T) {
	if lipSyncRisk(0.1, 0.8) < 0.8 {
		t.Fatal("cloned voice on a real-looking face should raise lip-sync risk")
	}
	if lipSyncRisk(0.1, 0.1) != 0 {
		t.Fatal("quiet face and voice should not invent lip-sync risk")
	}
}
