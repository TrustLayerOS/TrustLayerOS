package bot

import (
	"math"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

// Evaluate computes a bot probability score from behavioral signals in the session events.
// Missing interaction signals raise suspicion — clients that omit robotic flags are not assumed human.
func Evaluate(session *domain.Session, events []*domain.Event) domain.BotResult {
	botScore := 35.0 // uncertain baseline (not "assume human")
	var signals []string

	mouseEvents := 0
	typingEvents := 0
	hasAutomationSignal := false
	hasRoboticMouse := false
	hasAutomatedTyping := false
	hasPositiveHumanCue := false

	for _, ev := range events {
		switch ev.Type {
		case domain.EventTypeMouseActivity:
			mouseEvents++
			if robotic, ok := ev.Data["robotic"].(bool); ok && robotic {
				hasRoboticMouse = true
				botScore = math.Min(100, botScore+25)
			}
			if velocity, ok := ev.Data["velocity_variance"].(float64); ok {
				if velocity < 0.05 {
					botScore = math.Min(100, botScore+15)
					signals = append(signals, "uniform_mouse_velocity")
				} else if velocity >= 0.15 {
					hasPositiveHumanCue = true
					botScore = math.Max(0, botScore-8)
				}
			}

		case domain.EventTypeTypingPattern:
			typingEvents++
			if automated, ok := ev.Data["automated"].(bool); ok && automated {
				hasAutomatedTyping = true
				botScore = math.Min(100, botScore+30)
			}
			if variance, ok := ev.Data["cadence_variance"].(float64); ok {
				if variance < 0.02 {
					botScore = math.Min(100, botScore+20)
					signals = append(signals, "perfect_typing_cadence")
				} else if variance >= 0.08 {
					hasPositiveHumanCue = true
					botScore = math.Max(0, botScore-8)
				}
			}

		case domain.EventTypeSuspiciousActivity:
			if automation, ok := ev.Data["automation_framework"].(bool); ok && automation {
				hasAutomationSignal = true
				botScore = math.Min(100, botScore+40)
				signals = append(signals, "automation_framework_detected")
			}
		}
	}

	if mouseEvents == 0 && len(events) > 5 {
		botScore = math.Min(100, botScore+20)
		signals = append(signals, "no_mouse_activity")
	}
	if mouseEvents == 0 && typingEvents == 0 && len(events) > 0 {
		botScore = math.Min(100, botScore+10)
		signals = append(signals, "no_interaction_signals")
	}

	if typingEvents == 0 && session != nil && session.Type == domain.SessionTypeInterview {
		botScore = math.Min(100, botScore+15)
		signals = append(signals, "no_typing_detected")
	}

	if hasRoboticMouse {
		signals = append(signals, "robotic_mouse_movement")
	}
	if hasAutomatedTyping {
		signals = append(signals, "automated_typing_pattern")
	}
	if hasAutomationSignal {
		signals = append(signals, "selenium_or_playwright_detected")
	}
	if hasPositiveHumanCue {
		signals = append(signals, "human_variance_present")
	}

	isBot := botScore >= 60
	humanProb := math.Max(0, (100-botScore)/100.0)
	botProb := botScore / 100.0
	confidence := 0.55 + math.Min(0.30, float64(mouseEvents+typingEvents)*0.04)

	return domain.BotResult{
		BotProbability:   math.Round(botProb*1000) / 1000,
		HumanProbability: math.Round(humanProb*1000) / 1000,
		IsBot:            isBot,
		Confidence:       math.Round(confidence*100) / 100,
		Signals:          signals,
	}
}
