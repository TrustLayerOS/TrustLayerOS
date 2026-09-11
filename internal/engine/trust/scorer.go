package trust

import (
	"math"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

// Scorer calculates the trust score for a session based on its events.
type Scorer struct{}

func NewScorer() *Scorer { return &Scorer{} }

// Score computes the TrustScore from a slice of session events.
func (s *Scorer) Score(events []*domain.Event, reputation *domain.ReputationRecord) domain.TrustScore {
	components := s.extractComponents(events, reputation)

	raw := components.IdentityScore*0.30 +
		components.DeviceScore*0.25 +
		components.BehaviorScore*0.25 +
		components.NetworkScore*0.10 +
		components.ReputationScore*0.10

	final := math.Max(0, math.Min(100, raw-components.RiskPenalty))

	reasons, level := s.classify(final, components, events)

	confidence := s.computeConfidence(events)

	return domain.TrustScore{
		Score:      math.Round(final*10) / 10,
		Confidence: confidence,
		Level:      level,
		Reasons:    reasons,
		Components: components,
	}
}

// extractComponents maps events to score dimensions.
func (s *Scorer) extractComponents(events []*domain.Event, rep *domain.ReputationRecord) domain.TrustComponents {
	c := domain.TrustComponents{
		IdentityScore:   80, // baseline for unknown
		DeviceScore:     75,
		BehaviorScore:   80,
		NetworkScore:    85,
		ReputationScore: 50, // neutral for new users
		RiskPenalty:     0,
	}

	if rep != nil {
		c.ReputationScore = rep.Score
	}

	for _, ev := range events {
		switch ev.Type {
		case domain.EventTypeIdentityVerified:
			c.IdentityScore = math.Min(100, c.IdentityScore+15)
		case domain.EventTypeFaceMatchCompleted:
			if confidence, ok := ev.Data["confidence"].(float64); ok {
				c.IdentityScore = math.Min(100, c.IdentityScore+(confidence*10))
			} else {
				c.IdentityScore = math.Min(100, c.IdentityScore+10)
			}
		case domain.EventTypeVoiceVerified:
			c.IdentityScore = math.Min(100, c.IdentityScore+8)
		case domain.EventTypeLivenessPassed:
			c.IdentityScore = math.Min(100, c.IdentityScore+15)
		case domain.EventTypeLivenessFailed:
			c.IdentityScore = math.Max(0, c.IdentityScore-30)
			c.RiskPenalty += 20
		case domain.EventTypeVoiceCloneRisk:
			c.IdentityScore = math.Max(0, c.IdentityScore-20)
			c.RiskPenalty += 15
		case domain.EventTypeDeviceChange:
			c.DeviceScore = math.Max(0, c.DeviceScore-20)
			c.RiskPenalty += 10
		case domain.EventTypeBrowserChanged:
			c.DeviceScore = math.Max(0, c.DeviceScore-10)
		case domain.EventTypeMouseActivity:
			// Human-like mouse patterns increase behavior score
			c.BehaviorScore = math.Min(100, c.BehaviorScore+5)
		case domain.EventTypeTypingPattern:
			c.BehaviorScore = math.Min(100, c.BehaviorScore+5)
		case domain.EventTypeWindowSwitch:
			c.BehaviorScore = math.Max(0, c.BehaviorScore-8)
			c.RiskPenalty += 5
		case domain.EventTypeLoginAttempt:
			if failed, ok := ev.Data["failed"].(bool); ok && failed {
				c.IdentityScore = math.Max(0, c.IdentityScore-15)
				c.RiskPenalty += 10
			}
		case domain.EventTypeSuspiciousActivity:
			c.RiskPenalty += 20
		case domain.EventTypeDeepfakeDetected:
			if prob, ok := ev.Data["probability"].(float64); ok && prob > 0.7 {
				c.IdentityScore = math.Max(0, c.IdentityScore-40)
				c.RiskPenalty += 25
			}
		case domain.EventTypeAIAssistanceSignal:
			if prob, ok := ev.Data["probability"].(float64); ok && prob > 0.6 {
				c.BehaviorScore = math.Max(0, c.BehaviorScore-20)
				c.RiskPenalty += 15
			}
		}
	}

	return c
}

func (s *Scorer) classify(score float64, c domain.TrustComponents, events []*domain.Event) ([]string, domain.TrustLevel) {
	var level domain.TrustLevel
	switch {
	case score >= 90:
		level = domain.TrustLevelVeryTrusted
	case score >= 70:
		level = domain.TrustLevelTrusted
	case score >= 40:
		level = domain.TrustLevelSuspicious
	default:
		level = domain.TrustLevelHighRisk
	}

	var reasons []string

	if c.IdentityScore >= 85 {
		reasons = append(reasons, "Identity verified")
	} else if c.IdentityScore < 50 {
		reasons = append(reasons, "Identity verification incomplete or failed")
	}

	if c.DeviceScore >= 80 {
		reasons = append(reasons, "Trusted device")
	} else if c.DeviceScore < 50 {
		reasons = append(reasons, "New or untrusted device")
	}

	if c.BehaviorScore >= 75 {
		reasons = append(reasons, "Normal behavioral patterns")
	} else if c.BehaviorScore < 50 {
		reasons = append(reasons, "Unusual behavioral patterns detected")
	}

	if c.NetworkScore >= 80 {
		reasons = append(reasons, "Clean network signals")
	} else if c.NetworkScore < 50 {
		reasons = append(reasons, "Suspicious network signals")
	}

	if c.ReputationScore >= 70 {
		reasons = append(reasons, "Positive reputation history")
	} else if c.ReputationScore < 30 {
		reasons = append(reasons, "Negative reputation history")
	}

	// Count specific concerning events
	windowSwitches := 0
	for _, ev := range events {
		if ev.Type == domain.EventTypeWindowSwitch {
			windowSwitches++
		}
	}
	if windowSwitches > 3 {
		reasons = append(reasons, "Multiple window switches during session")
	}

	return reasons, level
}

func (s *Scorer) computeConfidence(events []*domain.Event) float64 {
	// More events = higher confidence in the score
	count := len(events)
	switch {
	case count >= 20:
		return 0.95
	case count >= 10:
		return 0.85
	case count >= 5:
		return 0.75
	case count >= 1:
		return 0.60
	default:
		return 0.40
	}
}
