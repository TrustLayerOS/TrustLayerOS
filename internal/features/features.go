package features

import (
	"github.com/trustlayer/trustlayeros/internal/domain"
)

// BotVector matches calibration tabular bot feature_names order.
func BotVector(session *domain.Session, events []*domain.Event) []float64 {
	mouse, typing := 0.0, 0.0
	robotic, autoType, automation := 0.0, 0.0, 0.0
	cadence, velocity := 0.5, 0.5
	for _, ev := range events {
		switch ev.Type {
		case domain.EventTypeMouseActivity:
			mouse++
			if b, ok := ev.Data["robotic"].(bool); ok && b {
				robotic = 1
			}
			if v, ok := asFloat(ev.Data["velocity_variance"]); ok {
				velocity = v
			}
		case domain.EventTypeTypingPattern:
			typing++
			if b, ok := ev.Data["automated"].(bool); ok && b {
				autoType = 1
			}
			if v, ok := asFloat(ev.Data["cadence_variance"]); ok {
				cadence = v
			}
		case domain.EventTypeSuspiciousActivity:
			if b, ok := ev.Data["automation_framework"].(bool); ok && b {
				automation = 1
			}
		}
	}
	noInteract := 0.0
	if mouse == 0 && typing == 0 && len(events) > 0 {
		noInteract = 1
	}
	return []float64{mouse, typing, robotic, autoType, automation, cadence, velocity, float64(len(events)), noInteract}
}

// FraudVector matches calibration fraud feature_names.
func FraudVector(events []*domain.Event) []float64 {
	deviceChanges, failed, suspicious, vpn, identity := 0.0, 0.0, 0.0, 0.0, 0.0
	for _, ev := range events {
		switch ev.Type {
		case domain.EventTypeDeviceChange:
			deviceChanges++
		case domain.EventTypeLoginAttempt:
			if b, ok := ev.Data["failed"].(bool); ok && b {
				failed++
			}
		case domain.EventTypeSuspiciousActivity:
			suspicious++
		case domain.EventTypeIdentityVerified:
			identity = 1
		}
		if b, ok := ev.Data["vpn_detected"].(bool); ok && b {
			vpn = 1
		}
	}
	return []float64{deviceChanges, failed, suspicious, vpn, identity, float64(len(events))}
}

// AnomalyVector matches calibration anomaly feature_names.
func AnomalyVector(session *domain.Session, events []*domain.Event) []float64 {
	windows, devices, suspicious, ai, failed := 0.0, 0.0, 0.0, 0.0, 0.0
	for _, ev := range events {
		switch ev.Type {
		case domain.EventTypeWindowSwitch:
			windows++
		case domain.EventTypeDeviceChange:
			devices++
		case domain.EventTypeSuspiciousActivity:
			suspicious++
		case domain.EventTypeAIAssistanceSignal:
			ai++
		case domain.EventTypeLoginAttempt:
			if b, ok := ev.Data["failed"].(bool); ok && b {
				failed++
			}
		}
	}
	return []float64{windows, devices, suspicious, ai, failed, float64(len(events))}
}

func asFloat(v interface{}) (float64, bool) {
	switch t := v.(type) {
	case float64:
		return t, true
	case float32:
		return float64(t), true
	case int:
		return float64(t), true
	case int64:
		return float64(t), true
	default:
		return 0, false
	}
}
