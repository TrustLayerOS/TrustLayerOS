package anomaly

import (
	"math"

	"github.com/trustlayer/trustlayeros/internal/calibration"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/features"
)

// Evaluate detects anomalies. Prefers calibrated logistic weights when present.
func Evaluate(session *domain.Session, events []*domain.Event) domain.AnomalyResult {
	if len(events) == 0 {
		return domain.AnomalyResult{AnomalyScore: 0, IsAnomaly: false, Deviations: []string{}}
	}
	if calibration.HasTabular() {
		x := features.AnomalyVector(session, events)
		p := calibration.Weights().Anomaly.Predict(x)
		th := calibration.Get()
		devs := []string{"calibrated_tabular_v0"}
		if x[0] > 3 {
			devs = append(devs, "excessive_window_switching")
		}
		if x[3] > 0 {
			devs = append(devs, "ai_assistance_in_interview")
		}
		score := p * 100
		return domain.AnomalyResult{
			AnomalyScore: math.Round(score*10) / 10,
			IsAnomaly:    p >= th.AnomalyFlag,
			Deviations:   devs,
		}
	}
	return EvaluateHeuristic(session, events)
}

// EvaluateHeuristic is the research fallback; also used for shadow scoring.
func EvaluateHeuristic(session *domain.Session, events []*domain.Event) domain.AnomalyResult {
	return evaluateHeuristic(session, events)
}

func evaluateHeuristic(session *domain.Session, events []*domain.Event) domain.AnomalyResult {
	var deviations []string
	anomalyScore := 0.0

	counts := make(map[domain.EventType]int)
	for _, ev := range events {
		counts[ev.Type]++
	}

	if wSwitches := counts[domain.EventTypeWindowSwitch]; wSwitches > 3 {
		anomalyScore += float64(wSwitches) * 8.0
		deviations = append(deviations, "excessive_window_switching")
	}
	if dc := counts[domain.EventTypeDeviceChange]; dc > 1 {
		anomalyScore += float64(dc) * 15.0
		deviations = append(deviations, "multiple_device_changes_in_session")
	}
	if sa := counts[domain.EventTypeSuspiciousActivity]; sa > 0 {
		anomalyScore += float64(sa) * 12.0
		deviations = append(deviations, "suspicious_activity_events")
	}
	if session != nil && session.Type == domain.SessionTypeInterview {
		if ai := counts[domain.EventTypeAIAssistanceSignal]; ai > 0 {
			anomalyScore += 25.0
			deviations = append(deviations, "ai_assistance_in_interview")
		}
	}
	failedLogins := 0
	for _, ev := range events {
		if ev.Type == domain.EventTypeLoginAttempt {
			if failed, ok := ev.Data["failed"].(bool); ok && failed {
				failedLogins++
			}
		}
	}
	if failedLogins >= 3 {
		anomalyScore += float64(failedLogins) * 10.0
		deviations = append(deviations, "repeated_authentication_failures")
	}
	deviations = append(deviations, "heuristic_fallback")

	anomalyScore = math.Max(0, math.Min(100, anomalyScore))
	return domain.AnomalyResult{
		AnomalyScore: math.Round(anomalyScore*10) / 10,
		IsAnomaly:    anomalyScore >= 40,
		Deviations:   deviations,
	}
}
