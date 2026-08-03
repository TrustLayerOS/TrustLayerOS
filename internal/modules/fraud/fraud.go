package fraud

import (
	"math"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

// Evaluate computes a fraud risk assessment for a session.
func Evaluate(session *domain.Session, events []*domain.Event) domain.FraudResult {
	score := 10.0 // baseline
	var factors []string

	deviceChanges := 0
	failedLogins := 0
	suspiciousEvents := 0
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
			suspiciousEvents++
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

	prob := score / 100.0
	return domain.FraudResult{
		FraudProbability: math.Round(prob*1000) / 1000,
		RiskScore:        math.Round(score*10) / 10,
		Factors:          factors,
	}
}
