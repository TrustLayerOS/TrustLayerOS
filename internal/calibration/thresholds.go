package calibration

import (
	_ "embed"
	"encoding/json"
	"math"
	"sync"
)

//go:embed thresholds.json
var thresholdsJSON []byte

//go:embed tabular_weights.json
var tabularWeightsJSON []byte

//go:embed human_map.json
var humanMapJSON []byte

// Thresholds is the single allow / verify / block contract for demo + policy.
type Thresholds struct {
	Version              string  `json:"version"`
	Calibrated           bool    `json:"calibrated"`
	CalibratedOn         string  `json:"calibrated_on,omitempty"`
	NSamples             int     `json:"n_samples"`
	MinSamplesForProd    int     `json:"min_samples_for_production"`
	HumanAllow           float64 `json:"human_allow"`
	HumanVerifyBelow     float64 `json:"human_verify_below"`
	DeepfakeBlock        float64 `json:"deepfake_block"`
	DeepfakeSuspicious   float64 `json:"deepfake_suspicious"`
	IntegrityReviewBelow float64 `json:"integrity_review_below"`
	LivenessPass         float64 `json:"liveness_pass"`
	VoiceCloneHigh       float64 `json:"voice_clone_high"`
	FraudBlock           float64 `json:"fraud_block"`
	BotIsBot             float64 `json:"bot_is_bot"`
	AnomalyFlag          float64 `json:"anomaly_flag"`
	LabelSource          string  `json:"label_source,omitempty"`
	Note                 string  `json:"note"`
}

// FieldProvenance labels evaluate JSON fields for API honesty.
type FieldProvenance struct {
	Field  string `json:"field"`
	Source string `json:"source"` // onnx | calibrated_tabular | rule | blend
	Note   string `json:"note"`
}

var (
	once       sync.Once
	thresholds Thresholds
	weights    TabularWeights
	humanMap   HumanCalibration
)

func load() {
	_ = json.Unmarshal(thresholdsJSON, &thresholds)
	_ = json.Unmarshal(tabularWeightsJSON, &weights)
	_ = json.Unmarshal(humanMapJSON, &humanMap)
	if thresholds.MinSamplesForProd == 0 {
		thresholds.MinSamplesForProd = 50
	}
}

// Get returns the active threshold table.
func Get() Thresholds {
	once.Do(load)
	return thresholds
}

// Weights returns calibrated tabular model coefficients.
func Weights() TabularWeights {
	once.Do(load)
	return weights
}

// HumanCalibration is the live-vs-not logistic fit. Empty coef means the linear blend is used.
type HumanCalibration struct {
	Version         string    `json:"version"`
	Source          string    `json:"source"`
	Note            string    `json:"note"`
	CalibratedOn    string    `json:"calibrated_on"`
	NSamples        int       `json:"n_samples"`
	NHoldout        int       `json:"n_holdout"`
	HoldoutAccuracy float64   `json:"holdout_accuracy"`
	LabelSource     string    `json:"label_source,omitempty"`
	FeatureNames    []string  `json:"feature_names"`
	Bias            float64   `json:"bias"`
	Coef            []float64 `json:"coef"`
}

func HumanMap() HumanCalibration {
	once.Do(load)
	return humanMap
}

// ApplyHuman maps the three evaluate inputs through the fitted logistic map.
func ApplyHuman(botHuman, identity, realMedia float64) (float64, bool) {
	m := HumanMap()
	if len(m.Coef) != 3 {
		return 0, false
	}
	z := m.Bias + m.Coef[0]*botHuman + m.Coef[1]*identity + m.Coef[2]*realMedia
	return sigmoid(z), true
}

// Provenance documents every top-level evaluate field.
func Provenance() []FieldProvenance {
	m := HumanMap()
	note := "Logistic map of bot_human, identity, and 1−deepfake. Not proof of personhood."
	if m.NSamples > 0 {
		note = m.Note
	}
	source := "calibrated_map"
	if len(m.Coef) != 3 {
		source = "blend"
		note = "0.40·bot_inverse + 0.35·interview_identity + 0.25·(1−deepfake); not a personhood model"
	}
	return []FieldProvenance{
		{Field: "human_probability", Source: source, Note: note},
		{Field: "deepfake_risk", Source: "onnx", Note: "ONNX deepfake/liveness/voice blend; uncalibrated until calibrated=true"},
		{Field: "integrity_score", Source: "rule", Note: "Interview module rule engine (window-switch, AI assist, liveness)"},
		{Field: "recommendation", Source: "rule", Note: "Policy engine using Thresholds"},
		{Field: "modules.bot", Source: "calibrated_tabular", Note: "Logistic vector when the sequence is missing; sequence head when mouse deltas or key delays are present. Supervised v0. Automation bits force a high score."},
		{Field: "modules.fraud", Source: "calibrated_tabular", Note: "Logistic weights from ml/eval when present; else heuristic"},
		{Field: "modules.anomaly", Source: "calibrated_tabular", Note: "Logistic weights from ml/eval when present; else heuristic"},
		{Field: "modules.deepfake", Source: "onnx", Note: "Server-scored media via ML service"},
		{Field: "modules.interview", Source: "rule", Note: "Event heuristics"},
		{Field: "trust_score", Source: "rule", Note: "Weighted trust scorer"},
		{Field: "risk_score", Source: "rule", Note: "Weighted risk scorer"},
	}
}

// CanClaimProduction is true only with calibration + enough samples.
func CanClaimProduction(t Thresholds) bool {
	return t.Calibrated && t.NSamples >= t.MinSamplesForProd && t.CalibratedOn != ""
}

// TabularWeights are logistic-regression coefficients for bot/fraud/anomaly.
type TabularWeights struct {
	Version  string              `json:"version"`
	Bot      LogisticModel       `json:"bot"`
	Fraud    LogisticModel       `json:"fraud"`
	Anomaly  LogisticModel       `json:"anomaly"`
	Sequence LogisticModel       `json:"sequence"`
	Features map[string][]string `json:"features"`
}

// LogisticModel is P(positive) = sigmoid(bias + sum w_i x_i).
type LogisticModel struct {
	Bias   float64   `json:"bias"`
	Coef   []float64 `json:"coef"`
	Labels []string  `json:"feature_names"`
}

// Predict returns probability in [0,1].
func (m LogisticModel) Predict(x []float64) float64 {
	if len(m.Coef) == 0 {
		return 0.5
	}
	z := m.Bias
	n := len(m.Coef)
	if len(x) < n {
		n = len(x)
	}
	for i := 0; i < n; i++ {
		z += m.Coef[i] * x[i]
	}
	return sigmoid(z)
}

func sigmoid(z float64) float64 {
	if z > 30 {
		return 1
	}
	if z < -30 {
		return 0
	}
	return 1 / (1 + math.Exp(-z))
}

// HasTabular returns true when calibrated weights are non-empty.
func HasTabular() bool {
	w := Weights()
	return len(w.Bot.Coef) > 0 && len(w.Fraud.Coef) > 0 && len(w.Anomaly.Coef) > 0
}
