package bot

import (
	"math"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

// Evaluate computes a bot probability score from behavioral signals in the session events.
func Evaluate(session *domain.Session, events []*domain.Event) domain.BotResult {
	botScore := 5.0 // low baseline — assume human by default
	var signals []string

	mouseEvents := 0
	typingEvents := 0
	hasAutomationSignal := false
	hasRoboticMouse := false
	hasAutomatedTyping := false

	for _, ev := range events {
		switch ev.Type {
		case domain.EventTypeMouseActivity:
			mouseEvents++
			if robotic, ok := ev.Data["robotic"].(bool); ok && robotic {
				hasRoboticMouse = true
				botScore = math.Min(100, botScore+25)
			}
			// Very uniform velocity = bot
			if velocity, ok := ev.Data["velocity_variance"].(float64); ok && velocity < 0.05 {
				botScore = math.Min(100, botScore+15)
				signals = append(signals, "uniform_mouse_velocity")
			}

		case domain.EventTypeTypingPattern:
			typingEvents++
			if automated, ok := ev.Data["automated"].(bool); ok && automated {
				hasAutomatedTyping = true
				botScore = math.Min(100, botScore+30)
			}
			// Perfect cadence = bot
			if variance, ok := ev.Data["cadence_variance"].(float64); ok && variance < 0.02 {
				botScore = math.Min(100, botScore+20)
				signals = append(signals, "perfect_typing_cadence")
			}

		case domain.EventTypeSuspiciousActivity:
			if automation, ok := ev.Data["automation_framework"].(bool); ok && automation {
				hasAutomationSignal = true
				botScore = math.Min(100, botScore+40)
				signals = append(signals, "automation_framework_detected")
			}
		}
	}

	// No mouse events in long session = suspicious
	if mouseEvents == 0 && len(events) > 5 {
		botScore = math.Min(100, botScore+20)
		signals = append(signals, "no_mouse_activity")
	}

	// No typing in sessions that expect it
	if typingEvents == 0 && session.Type == domain.SessionTypeInterview {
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

	isBot := botScore >= 60
	humanProb := math.Max(0, (100-botScore)/100.0)
	botProb := botScore / 100.0
	confidence := 0.70 + math.Min(0.25, float64(len(events))*0.01)

	return domain.BotResult{
		BotProbability:   math.Round(botProb*1000) / 1000,
		HumanProbability: math.Round(humanProb*1000) / 1000,
		IsBot:            isBot,
		Confidence:       math.Round(confidence*100) / 100,
		Signals:          signals,
	}
}
