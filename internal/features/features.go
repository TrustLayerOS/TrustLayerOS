package features

import (
	"math"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

// Bot feature indexes. Order matches ml/eval/run_eval.py BOT_FEATURES.
const (
	BotMouse = iota
	BotTyping
	BotRobotic
	BotAutoType
	BotAutomation
	BotCadence
	BotVelocity
	BotEventCount
	BotNoInteract
	BotWebdriver
	BotHeadlessUA
	BotAutomationGlobal
	BotLanguagesEmpty
	BotSwiftShader
	BotStraightLine
	BotTeleport
	BotLowCurvature
	BotPaste
	BotNoCorrections
	BotHoneypot
	BotReplay
	BotFailedLogins
	BotNewDevice
	BotScriptedLogin
	BotSeqUniform
	BotSeqLateWiggle
	BotKeyDelayLow
	BotFeatureCount
)

// Sequence feature indexes. Order matches ml/eval/run_eval.py SEQ_FEATURES.
const (
	SeqUniform = iota
	SeqLateWiggle
	SeqKeyDelayLow
	SeqStraight
	SeqTeleport
	SeqPaste
	SeqNoCorrections
	SeqHoneypot
	SeqReplay
	SeqWebdriver
	SeqHeadless
	SeqAutomationGlobal
	SeqLanguagesEmpty
	SeqSwiftShader
	SeqFeatureCount
)

type behaviorScan struct {
	mouse, typing                      float64
	robotic, autoType, automation      float64
	cadence, velocity                  float64
	webdriver, headless, autoGlobal    float64
	langEmpty, swift                   float64
	straight, teleport, lowCurve       float64
	paste, noCorrect, honeypot, replay float64
	failed, newDevice, vpn             float64
	windows                            float64
	dx                                 []float64
	delays                             []float64
	challengeFailed                    float64
	challengePassed                    float64
}

func scanBehavior(events []*domain.Event) behaviorScan {
	s := behaviorScan{cadence: 0.5, velocity: 0.5}
	for _, ev := range events {
		if ev == nil || ev.Data == nil {
			if ev != nil && ev.Type == domain.EventTypeMouseActivity {
				s.mouse++
			}
			continue
		}
		d := ev.Data
		switch ev.Type {
		case domain.EventTypeMouseActivity:
			s.mouse++
			if truthy(d["robotic"]) {
				s.robotic = 1
			}
			if v, ok := asFloat(d["velocity_variance"]); ok {
				s.velocity = v
			}
			if v, ok := asFloat(d["straight_line_ratio"]); ok && v > s.straight {
				s.straight = v
			}
			if v, ok := asFloat(d["curvature"]); ok && v < 0.15 {
				s.lowCurve = 1
			}
			if v, ok := asFloat(d["teleport_gaps"]); ok && v >= 1 {
				s.teleport = 1
			}
			if v, ok := asFloat(d["replay_similarity"]); ok && v > s.replay {
				s.replay = v
			}
			if dx := asFloats(d["mouse_dx"]); len(dx) > len(s.dx) {
				s.dx = dx
			}
		case domain.EventTypeTypingPattern:
			s.typing++
			if truthy(d["automated"]) {
				s.autoType = 1
			}
			if v, ok := asFloat(d["cadence_variance"]); ok {
				s.cadence = v
			}
			if truthy(d["paste_burst"]) {
				s.paste = 1
			}
			if truthy(d["no_corrections"]) {
				s.noCorrect = 1
			}
			if delays := asFloats(d["key_delays"]); len(delays) > len(s.delays) {
				s.delays = delays
			}
		case domain.EventTypeSuspiciousActivity:
			if truthy(d["automation_framework"]) {
				s.automation = 1
			}
			if truthy(d["honeypot"]) {
				s.honeypot = 1
			}
			if truthy(d["webdriver"]) {
				s.webdriver = 1
			}
			if truthy(d["headless_ua"]) {
				s.headless = 1
			}
			if truthy(d["automation_global"]) {
				s.autoGlobal = 1
			}
			if truthy(d["languages_empty"]) {
				s.langEmpty = 1
			}
			if truthy(d["webgl_swiftshader"]) {
				s.swift = 1
			}
		case domain.EventTypeLoginAttempt:
			if truthy(d["failed"]) {
				s.failed++
			}
		case domain.EventTypeDeviceChange:
			if truthy(d["is_new"]) {
				s.newDevice++
			}
		case domain.EventTypeWindowSwitch:
			s.windows++
		case domain.EventTypeBotChallengePassed, domain.EventTypeBotChallengeFailed:
			if truthy(d["challenge_bound"]) {
				if passed, ok := d["challenge_passed"].(bool); ok && passed {
					s.challengePassed = 1
				} else {
					s.challengeFailed = 1
				}
			}
		}
		if truthy(d["vpn_detected"]) {
			s.vpn = 1
		}
	}
	return s
}

// BotVector matches calibration tabular bot feature_names order.
func BotVector(session *domain.Session, events []*domain.Event) []float64 {
	s := scanBehavior(events)
	noInteract := 0.0
	if s.mouse == 0 && s.typing == 0 && len(events) > 0 {
		noInteract = 1
	}
	uniform, late, delayLow := sequenceBits(s.dx, s.delays)
	scripted := 0.0
	if s.failed >= 3 && s.mouse == 0 && s.vpn == 0 {
		scripted = 1
	}
	if s.straight >= 0.85 {
		s.lowCurve = 1
	}
	return []float64{
		s.mouse, s.typing, s.robotic, s.autoType, s.automation, s.cadence, s.velocity, float64(len(events)), noInteract,
		s.webdriver, s.headless, s.autoGlobal, s.langEmpty, s.swift,
		s.straight, s.teleport, s.lowCurve, s.paste, s.noCorrect, s.honeypot, s.replay,
		s.failed, s.newDevice, scripted,
		uniform, late, delayLow,
	}
}

// SequenceVector is the short head used when a capped mouse or key sequence exists.
func SequenceVector(events []*domain.Event) []float64 {
	s := scanBehavior(events)
	uniform, late, delayLow := sequenceBits(s.dx, s.delays)
	if s.straight >= 0.85 {
		s.lowCurve = 1
	}
	_ = s.lowCurve
	return []float64{
		uniform, late, delayLow,
		s.straight, s.teleport, s.paste, s.noCorrect, s.honeypot, s.replay,
		s.webdriver, s.headless, s.autoGlobal, s.langEmpty, s.swift,
	}
}

// HasSequence is true when the client sent a capped delta or delay list.
func HasSequence(events []*domain.Event) bool {
	s := scanBehavior(events)
	return len(s.dx) >= 4 || len(s.delays) >= 4
}

// WindowSwitches counts tab-blur events for interview bot signals.
func WindowSwitches(events []*domain.Event) float64 {
	return scanBehavior(events).windows
}

// ChallengeOutcome is 1 when a bound click-the-shape failed, -1 when it passed, 0 otherwise.
func ChallengeOutcome(events []*domain.Event) float64 {
	s := scanBehavior(events)
	if s.challengeFailed > 0 {
		return 1
	}
	if s.challengePassed > 0 {
		return -1
	}
	return 0
}

func sequenceBits(dx, delays []float64) (uniform, late, delayLow float64) {
	if len(dx) >= 8 {
		abs := make([]float64, len(dx))
		for i, v := range dx {
			abs[i] = math.Abs(v)
		}
		mean := meanOf(abs)
		if stddev(abs, mean) < 0.35 && mean > 0.4 {
			uniform = 1
		}
		half := len(abs) / 2
		early := meanOf(abs[:half])
		lateMean := meanOf(abs[half:])
		if early < 0.4 && lateMean > 1.5 {
			late = 1
		}
	}
	if len(delays) >= 4 {
		mean := meanOf(delays)
		if mean > 0 && stddev(delays, mean)/mean < 0.08 {
			delayLow = 1
		}
	}
	return uniform, late, delayLow
}

func meanOf(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range xs {
		sum += v
	}
	return sum / float64(len(xs))
}

func stddev(xs []float64, mean float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range xs {
		d := v - mean
		sum += d * d
	}
	return math.Sqrt(sum / float64(len(xs)))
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

func truthy(v interface{}) bool {
	b, ok := v.(bool)
	return ok && b
}

func asFloats(v interface{}) []float64 {
	switch t := v.(type) {
	case []float64:
		return capSeq(t)
	case []interface{}:
		out := make([]float64, 0, len(t))
		for _, item := range t {
			if f, ok := asFloat(item); ok {
				out = append(out, f)
			}
		}
		return capSeq(out)
	default:
		return nil
	}
}

func capSeq(in []float64) []float64 {
	if len(in) > 32 {
		return in[:32]
	}
	return in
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
