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

func TestHumanMapIsNotTheLinearBlend(t *testing.T) {
	m := HumanMap()
	if m.NSamples < 50 {
		t.Fatalf("human map missing samples: %+v", m)
	}
	p, ok := ApplyHuman(0.8, 0.8, 0.9)
	if !ok || p <= 0 || p >= 1 {
		t.Fatalf("map did not apply: p=%v ok=%v", p, ok)
	}
	blend := 0.8*0.40 + 0.8*0.35 + 0.9*0.25
	if p == blend {
		t.Fatalf("map collapsed to the old blend %v", blend)
	}
	found := false
	for _, row := range Provenance() {
		if row.Field == "human_probability" && row.Source == "calibrated_map" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected human_probability provenance source calibrated_map")
	}
}

func TestProvenance(t *testing.T) {
	if len(Provenance()) < 5 {
		t.Fatal("expected provenance rows")
	}
}
