package deepfake

import "testing"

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

func TestLipSyncIsAHeuristic(t *testing.T) {
	if lipSyncRisk(0.1, 0.8) < 0.8 {
		t.Fatal("cloned voice on a real-looking face should raise lip-sync risk")
	}
	if lipSyncRisk(0.1, 0.1) != 0 {
		t.Fatal("quiet face and voice should not invent lip-sync risk")
	}
}
