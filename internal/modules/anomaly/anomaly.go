package anomaly

import (
	"math"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

// Evaluate detects behavioral anomalies in a session compared to expected patterns.
func Evaluate(session *domain.Session, events []*domain.Event) domain.AnomalyResult {
	if len(events) == 0 {
		return domain.AnomalyResult{
			AnomalyScore: 0,
			IsAnomaly:    false,
			Deviations:   []string{},
		}
	}

	var deviations []string
	anomalyScore := 0.0

	// Count event types
	counts := make(map[domain.EventType]int)
	for _, ev := range events {
		counts[ev.Type]++
	}

	// High number of window switches relative to session length
	if wSwitches := counts[domain.EventTypeWindowSwitch]; wSwitches > 3 {
		dev := float64(wSwitches) * 8.0
		anomalyScore += dev
		deviations = append(deviations, "excessive_window_switching")
	}

	// Multiple device changes in one session
	if dc := counts[domain.EventTypeDeviceChange]; dc > 1 {
		anomalyScore += float64(dc) * 15.0
		deviations = append(deviations, "multiple_device_changes_in_session")
	}

	// Multiple suspicious activity events
	if sa := counts[domain.EventTypeSuspiciousActivity]; sa > 0 {
		anomalyScore += float64(sa) * 12.0
		deviations = append(deviations, "suspicious_activity_events")
	}

	// AI assistance in contexts where it's unexpected
	if session.Type == domain.SessionTypeInterview {
		if ai := counts[domain.EventTypeAIAssistanceSignal]; ai > 0 {
			anomalyScore += 25.0
			deviations = append(deviations, "ai_assistance_in_interview")
		}
	}

	// Multiple failed logins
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

	// Clamp to 0-100
	anomalyScore = math.Max(0, math.Min(100, anomalyScore))
	isAnomaly := anomalyScore >= 40

	return domain.AnomalyResult{
		AnomalyScore: math.Round(anomalyScore*10) / 10,
		IsAnomaly:    isAnomaly,
		Deviations:   deviations,
	}
}
