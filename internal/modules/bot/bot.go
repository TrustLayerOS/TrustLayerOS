package bot

import (
	"context"
	"math"

	"github.com/trustlayer/trustlayeros/internal/calibration"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/features"
)

// Evaluate computes bot probability. Prefers calibrated logistic weights when present.
// A capped mouse or key sequence uses the sequence head. Missing sequences stay on the logistic vector.
func Evaluate(session *domain.Session, events []*domain.Event) domain.BotResult {
	return EvaluateContext(context.Background(), session, events)
}

// EvaluateContext is Evaluate with the caller context, so shared replay memory
// can use the org retention lookup and Redis from this request.
func EvaluateContext(ctx context.Context, session *domain.Session, events []*domain.Event) domain.BotResult {
	if ctx == nil {
		ctx = context.Background()
	}
	var res domain.BotResult
	if calibration.HasTabular() {
		res = evaluateCalibrated(session, events)
	} else {
		res = evaluateHeuristic(session, events)
	}
	res = applySequence(res, events)
	res = applyPasskey(res, events)
	return applyFloors(ctx, res, session, events)
}

// EvaluateHeuristic is the research fallback; also used for shadow scoring.
func EvaluateHeuristic(session *domain.Session, events []*domain.Event) domain.BotResult {
	return evaluateHeuristic(session, events)
}

func evaluateCalibrated(session *domain.Session, events []*domain.Event) domain.BotResult {
	x := features.BotVector(session, events)
	p := calibration.Weights().Bot.Predict(x)
	th := calibration.Get()
	signals := []string{"calibrated_tabular_v0"}
	if len(x) > features.BotNoInteract && x[features.BotNoInteract] > 0.5 {
		signals = append(signals, "no_interaction_signals")
	}
	if len(x) > features.BotRobotic && x[features.BotRobotic] > 0.5 {
		signals = append(signals, "robotic_mouse_movement")
	}
	if len(x) > features.BotAutomation && x[features.BotAutomation] > 0.5 {
		signals = append(signals, "automation_framework_detected")
	}
	isBot := p >= th.BotIsBot
	return domain.BotResult{
		BotProbability:   round3(p),
		HumanProbability: round3(1 - p),
		IsBot:            isBot,
		Confidence:       0.72,
		Signals:          signals,
	}
}

func evaluateHeuristic(session *domain.Session, events []*domain.Event) domain.BotResult {
	botScore := 35.0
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
	signals = append(signals, "heuristic_fallback")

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

func applySequence(res domain.BotResult, events []*domain.Event) domain.BotResult {
	seq := calibration.Weights().Sequence
	if !features.HasSequence(events) || len(seq.Coef) != features.SeqFeatureCount {
		return res
	}
	p := seq.Predict(features.SequenceVector(events))
	res.BotProbability = round3(p)
	res.HumanProbability = round3(1 - p)
	res.IsBot = p >= calibration.Get().BotIsBot
	res.Signals = append([]string{"sequence_supervised_v0"}, res.Signals...)
	res.Confidence = 0.7
	return res
}

func applyFloors(ctx context.Context, res domain.BotResult, session *domain.Session, events []*domain.Event) domain.BotResult {
	x := features.BotVector(session, events)
	if len(x) < features.BotFeatureCount {
		return res
	}
	p := res.BotProbability
	env := x[features.BotWebdriver] + x[features.BotHeadlessUA] + x[features.BotAutomationGlobal] + x[features.BotLanguagesEmpty] + x[features.BotSwiftShader]
	if env > 0 || x[features.BotAutomation] > 0.5 {
		p = math.Max(p, 0.92)
		res.Signals = append(res.Signals, "automation_environment")
	}
	if x[features.BotHoneypot] > 0.5 {
		p = math.Max(p, 0.90)
		res.Signals = append(res.Signals, "honeypot_filled")
	}
	if x[features.BotStraightLine] >= 0.85 && x[features.BotMouse] > 0 {
		p = math.Max(p, 0.85)
		res.Signals = append(res.Signals, "straight_line_path")
	}
	if x[features.BotTeleport] > 0.5 {
		p = math.Max(p, 0.75)
		res.Signals = append(res.Signals, "teleport_gap")
	}
	if x[features.BotPaste] > 0.5 && x[features.BotNoCorrections] > 0.5 {
		p = math.Max(p, 0.80)
		res.Signals = append(res.Signals, "paste_burst")
	}
	replay := math.Max(x[features.BotReplay], replayHit(ctx, session, events))
	if replay >= 0.8 {
		p = math.Max(p, 0.88)
		res.Signals = append(res.Signals, "replayed_trajectory")
	}
	if x[features.BotScriptedLogin] > 0.5 {
		res.Signals = append(res.Signals, "scripted_login")
		if session != nil && session.Type == domain.SessionTypeAuthentication {
			p = math.Max(p, 0.82)
		}
	}
	if x[features.BotSeqLateWiggle] > 0.5 && x[features.BotMouse] > 0 {
		p = math.Max(p, 0.78)
		res.Signals = append(res.Signals, "late_wiggle")
	}
	if features.ChallengeOutcome(events) > 0 {
		p = math.Max(p, 0.90)
		res.Signals = append(res.Signals, "bot_challenge_failed")
	} else if features.ChallengeOutcome(events) < 0 {
		res.Signals = append(res.Signals, "bot_challenge_passed")
	}
	if session != nil && session.Type == domain.SessionTypeInterview && features.WindowSwitches(events) >= 6 {
		res.Signals = append(res.Signals, "window_switch_burst")
	}
	res.BotProbability = round3(p)
	res.HumanProbability = round3(1 - p)
	res.IsBot = res.BotProbability >= calibration.Get().BotIsBot
	return res
}

func applyPasskey(res domain.BotResult, events []*domain.Event) domain.BotResult {
	if !passkeyBound(events) {
		return res
	}
	res.BotProbability = round3(res.BotProbability * 0.55)
	res.HumanProbability = round3(1 - res.BotProbability)
	res.IsBot = res.BotProbability >= calibration.Get().BotIsBot
	res.Signals = append(res.Signals, "passkey_present")
	return res
}

func passkeyBound(events []*domain.Event) bool {
	for _, ev := range events {
		if ev.Type != domain.EventTypePasskeyVerified || ev.Data == nil {
			continue
		}
		if bound, _ := ev.Data["challenge_bound"].(bool); bound {
			return true
		}
	}
	return false
}

func round3(v float64) float64 {
	return math.Round(v*1000) / 1000
}
