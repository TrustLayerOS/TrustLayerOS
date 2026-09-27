package risk

import (
	"math"

	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/eventdata"
)

// Scorer calculates risk scores from session events.
type Scorer struct{}

func NewScorer() *Scorer { return &Scorer{} }

// Score computes the RiskScore from session events.
func (s *Scorer) Score(events []*domain.Event, reputation *domain.ReputationRecord) domain.RiskScore {
	dims := s.extractDimensions(events, reputation)

	raw := dims.IdentityRisk*0.25 +
		dims.DeviceRisk*0.20 +
		dims.BehaviorRisk*0.20 +
		dims.NetworkRisk*0.15 +
		dims.ReputationRisk*0.10 +
		dims.ContentRisk*0.10

	score := math.Max(0, math.Min(100, raw))
	level := riskLevel(score)
	factors, primaryFactors := s.buildFactors(dims, events)
	confidence := s.computeConfidence(events)

	return domain.RiskScore{
		Score:          math.Round(score*10) / 10,
		Level:          level,
		Factors:        factors,
		PrimaryFactors: primaryFactors,
		Confidence:     confidence,
		Dimensions:     dims,
	}
}

func (s *Scorer) extractDimensions(events []*domain.Event, rep *domain.ReputationRecord) domain.RiskDimensions {
	dims := domain.RiskDimensions{
		IdentityRisk:   10, // baseline low risk
		DeviceRisk:     10,
		BehaviorRisk:   10,
		NetworkRisk:    10,
		ReputationRisk: 20, // slightly elevated for unknowns
		ContentRisk:    5,
	}

	if rep != nil {
		// Invert reputation score to get risk (100 rep = 0 risk, 0 rep = 100 risk)
		dims.ReputationRisk = 100 - rep.Score
	}

	failedLogins := 0
	windowSwitches := 0
	suspiciousEvents := 0
	maxClone := 0.0
	sawClone := false
	unscoredVoice := false

	for _, ev := range events {
		switch ev.Type {
		case domain.EventTypeLoginAttempt:
			if failed, ok := ev.Data["failed"].(bool); ok && failed {
				failedLogins++
				dims.IdentityRisk = math.Min(100, dims.IdentityRisk+20)
			}

		case domain.EventTypeDeviceChange:
			dims.DeviceRisk = math.Min(100, dims.DeviceRisk+25)

		case domain.EventTypeBrowserChanged:
			dims.DeviceRisk = math.Min(100, dims.DeviceRisk+10)

		case domain.EventTypeWindowSwitch:
			windowSwitches++
			dims.BehaviorRisk = math.Min(100, dims.BehaviorRisk+float64(windowSwitches*5))

		case domain.EventTypeSuspiciousActivity:
			suspiciousEvents++
			dims.BehaviorRisk = math.Min(100, dims.BehaviorRisk+15)
			dims.IdentityRisk = math.Min(100, dims.IdentityRisk+10)

		case domain.EventTypeDeepfakeDetected:
			if prob, ok := ev.Data["probability"].(float64); ok {
				dims.ContentRisk = math.Min(100, dims.ContentRisk+prob*80)
				dims.IdentityRisk = math.Min(100, dims.IdentityRisk+prob*60)
			} else {
				dims.ContentRisk = math.Min(100, dims.ContentRisk+60)
			}

		case domain.EventTypeLivenessFailed:
			dims.IdentityRisk = math.Min(100, dims.IdentityRisk+40)
			dims.ContentRisk = math.Min(100, dims.ContentRisk+25)

		case domain.EventTypeVoiceCloneRisk, domain.EventTypeVoiceLiveness:
			if ev.Data == nil {
				if ev.Type == domain.EventTypeVoiceCloneRisk {
					unscoredVoice = true
				}
				continue
			}
			prob, ok := eventdata.Float(ev.Data["clone_probability"])
			if !ok {
				prob, ok = eventdata.Float(ev.Data["probability"])
			}
			if ok {
				sawClone = true
				if prob > maxClone {
					maxClone = prob
				}
			} else if ev.Type == domain.EventTypeVoiceCloneRisk {
				unscoredVoice = true
			}

		case domain.EventTypeAIAssistanceSignal:
			if prob, ok := ev.Data["probability"].(float64); ok {
				dims.ContentRisk = math.Min(100, dims.ContentRisk+prob*50)
				dims.BehaviorRisk = math.Min(100, dims.BehaviorRisk+prob*30)
			}

		case domain.EventTypeMouseActivity:
			// Robotic mouse pattern indicator
			if robotic, ok := ev.Data["robotic"].(bool); ok && robotic {
				dims.BehaviorRisk = math.Min(100, dims.BehaviorRisk+20)
			}

		case domain.EventTypeTypingPattern:
			// Detect automation (perfect timing = suspicious)
			if automated, ok := ev.Data["automated"].(bool); ok && automated {
				dims.BehaviorRisk = math.Min(100, dims.BehaviorRisk+25)
			}
		}

		// Check for vpn/proxy network signals in any event metadata
		if proxy, ok := ev.Data["vpn_detected"].(bool); ok && proxy {
			dims.NetworkRisk = math.Min(100, dims.NetworkRisk+20)
		}
		if tor, ok := ev.Data["tor_detected"].(bool); ok && tor {
			dims.NetworkRisk = math.Min(100, dims.NetworkRisk+40)
		}
	}

	// Velocity check: many failed logins = credential stuffing
	if failedLogins >= 5 {
		dims.IdentityRisk = math.Min(100, dims.IdentityRisk+30)
	}
	// One contribution for the whole call: the loudest clone window.
	if sawClone {
		dims.ContentRisk = math.Min(100, dims.ContentRisk+maxClone*70)
	}
	if unscoredVoice {
		dims.ContentRisk = math.Min(100, dims.ContentRisk+40)
	}

	return dims
}

func (s *Scorer) buildFactors(dims domain.RiskDimensions, events []*domain.Event) (factors []string, primary []string) {
	if dims.IdentityRisk > 60 {
		factors = append(factors, "identity_risk_elevated")
		primary = append(primary, "High identity risk detected")
	}
	if dims.DeviceRisk > 50 {
		factors = append(factors, "device_anomaly")
		primary = append(primary, "Device change or anomaly detected")
	}
	if dims.BehaviorRisk > 50 {
		factors = append(factors, "behavior_anomaly")
		primary = append(primary, "Abnormal behavioral patterns")
	}
	if dims.NetworkRisk > 50 {
		factors = append(factors, "network_risk")
		primary = append(primary, "Suspicious network signals (VPN/proxy/TOR)")
	}
	if dims.ReputationRisk > 60 {
		factors = append(factors, "reputation_risk")
		primary = append(primary, "Entity has negative reputation history")
	}
	if dims.ContentRisk > 50 {
		factors = append(factors, "content_risk")
		primary = append(primary, "AI-generated or synthetic content detected")
	}

	// Specific signals
	for _, ev := range events {
		switch ev.Type {
		case domain.EventTypeDeepfakeDetected:
			factors = append(factors, "deepfake_signal")
		case domain.EventTypeAIAssistanceSignal:
			factors = append(factors, "ai_assistance_signal")
		case domain.EventTypeSuspiciousActivity:
			factors = append(factors, "suspicious_activity")
		}
	}

	if len(factors) == 0 {
		factors = append(factors, "no_significant_risk")
	}

	return factors, primary
}

func (s *Scorer) computeConfidence(events []*domain.Event) float64 {
	count := len(events)
	switch {
	case count >= 15:
		return 0.93
	case count >= 8:
		return 0.82
	case count >= 3:
		return 0.70
	default:
		return 0.50
	}
}

func riskLevel(score float64) domain.RiskLevel {
	switch {
	case score <= 20:
		return domain.RiskLevelLow
	case score <= 50:
		return domain.RiskLevelModerate
	case score <= 80:
		return domain.RiskLevelHigh
	default:
		return domain.RiskLevelCritical
	}
}
