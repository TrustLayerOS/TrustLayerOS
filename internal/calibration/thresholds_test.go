package calibration

import "testing"

func TestThresholdsLoad(t *testing.T) {
	th := Get()
	if th.HumanAllow < 0.7 {
		t.Fatalf("human_allow too low: %v", th.HumanAllow)
	}
	if !CanClaimProduction(th) {
		t.Fatal("expected calibrated thresholds with enough samples")
	}
}

func TestTabularPredict(t *testing.T) {
	if !HasTabular() {
		t.Fatal("expected tabular weights")
	}
	w := Weights()
	// High automation features should score as bot-like
	p := w.Bot.Predict([]float64{0, 0, 1, 1, 1, 0.01, 0.01, 10, 1})
	if p < 0.5 {
		t.Fatalf("expected high bot prob, got %v", p)
	}
	// Human-like variance
	p2 := w.Bot.Predict([]float64{20, 15, 0, 0, 0, 0.2, 0.25, 40, 0})
	if p2 > 0.45 {
		t.Fatalf("expected low bot prob for human-like, got %v", p2)
	}
}

func TestProvenance(t *testing.T) {
	if len(Provenance()) < 5 {
		t.Fatal("expected provenance rows")
	}
}
