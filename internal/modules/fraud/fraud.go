package fraud

import (
	"math"

	"github.com/trustlayer/trustlayeros/internal/calibration"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/features"
)

// Evaluate computes fraud risk. Prefers calibrated logistic weights when present.
func Evaluate(session *domain.Session, events []*domain.Event) domain.FraudResult {
	if calibration.HasTabular() {
		x := features.FraudVector(events)
		p := calibration.Weights().Fraud.Predict(x)
		factors := []string{"calibrated_tabular_v0"}
		if x[0] > 0 {
			factors = append(factors, "device_change_detected")
		}
		if x[1] >= 3 {
			factors = append(factors, "credential_stuffing_pattern")
		}
		if x[3] > 0.5 {
			factors = append(factors, "suspicious_network")
		}
		return domain.FraudResult{
			FraudProbability: math.Round(p*1000) / 1000,
			RiskScore:        math.Round(p*1000) / 10,
			Factors:          factors,
		}
	}
	return EvaluateHeuristic(session, events)
}

// EvaluateHeuristic is the research fallback; also used for shadow scoring.
func EvaluateHeuristic(session *domain.Session, events []*domain.Event) domain.FraudResult {
	return evaluateHeuristic(session, events)
}

func evaluateHeuristic(session *domain.Session, events []*domain.Event) domain.FraudResult {
	score := 10.0
	var factors []string

	deviceChanges := 0
	failedLogins := 0
	networkRisk := false

	for _, ev := range events {
		switch ev.Type {
		case domain.EventTypeDeviceChange:
			deviceChanges++
			score = math.Min(100, score+25)
			factors = append(factors, "device_change_detected")

		case domain.EventTypeLoginAttempt:
			if failed, ok := ev.Data["failed"].(bool); ok && failed {
				failedLogins++
			}

		case domain.EventTypeSuspiciousActivity:
			score = math.Min(100, score+15)
			factors = append(factors, "suspicious_activity")

		case domain.EventTypeIdentityVerified:
			score = math.Max(0, score-10)
		}

		if vpn, ok := ev.Data["vpn_detected"].(bool); ok && vpn {
			networkRisk = true
		}
	}

	if failedLogins >= 3 {
		score = math.Min(100, score+float64(failedLogins*8))
		factors = append(factors, "credential_stuffing_pattern")
	}

	if networkRisk {
		score = math.Min(100, score+20)
		factors = append(factors, "suspicious_network")
	}

	if deviceChanges > 1 {
		factors = append(factors, "multiple_device_changes")
	}
	factors = append(factors, "heuristic_fallback")

	prob := score / 100.0
	return domain.FraudResult{
		FraudProbability: math.Round(prob*1000) / 1000,
		RiskScore:        math.Round(score*10) / 10,
		Factors:          factors,
	}
}
