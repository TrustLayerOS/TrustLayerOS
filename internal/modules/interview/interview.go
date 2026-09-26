package interview

import (
	"math"

	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/eventdata"
)

// Evaluate computes an interview integrity score combining identity,
// AI assistance detection, liveness, and behavioral analysis.
//
// With no events the result is conservative (review / low identity), not a
// fake high-trust pass. Client-asserted liveness / face-match confidence
// without server_scored is ignored.
func Evaluate(session *domain.Session, events []*domain.Event) domain.InterviewIntegrityResult {
	identityScore := 50.0
	aiAssistanceProb := 0.15
	behaviorScore := 50.0
	var riskFactors []string

	windowSwitches := 0
	faceMatchDone := false
	voiceVerified := false
	livenessPassed := false
	livenessFailed := false

	for _, ev := range events {
		serverScored := false
		if ev.Data != nil {
			serverScored, _ = ev.Data["server_scored"].(bool)
		}

		switch ev.Type {

		case domain.EventTypeFaceMatchCompleted:
			if !serverScored {
				riskFactors = append(riskFactors, "client_face_match_ignored")
				continue
			}
			faceMatchDone = true
			if confidence, ok := eventdata.Float(ev.Data["confidence"]); ok {
				if confidence < 0.7 {
					identityScore = math.Max(0, identityScore-30)
					riskFactors = append(riskFactors, "face_match_low_confidence")
				} else {
					identityScore = math.Min(100, identityScore+20)
					riskFactors = append(riskFactors, "face_match_"+trimConf(confidence))
				}
			} else {
				identityScore = math.Min(100, identityScore+10)
			}

		case domain.EventTypeLivenessPassed:
			if serverScored {
				if p, ok := ev.Data["liveness_passed"].(bool); ok && p {
					livenessPassed = true
					identityScore = math.Min(100, identityScore+18)
					riskFactors = append(riskFactors, "liveness_passed")
				} else if p, ok := ev.Data["liveness_passed"].(bool); ok && !p {
					livenessFailed = true
					identityScore = math.Max(0, identityScore-35)
					riskFactors = append(riskFactors, "liveness_failed")
				} else {
					riskFactors = append(riskFactors, "client_liveness_ignored")
				}
			} else {
				riskFactors = append(riskFactors, "client_liveness_ignored")
			}

		case domain.EventTypeLivenessFailed:
			livenessFailed = true
			identityScore = math.Max(0, identityScore-35)
			riskFactors = append(riskFactors, "liveness_failed")

		case domain.EventTypeVoiceVerified, domain.EventTypeVoiceLiveness:
			if !serverScored && ev.Type == domain.EventTypeVoiceVerified {
				riskFactors = append(riskFactors, "client_voice_verified_ignored")
				continue
			}
			voiceVerified = true
			if serverScored {
				if clone, ok := eventdata.Float(ev.Data["clone_probability"]); ok && clone > 0.5 {
					identityScore = math.Max(0, identityScore-25)
					riskFactors = append(riskFactors, "voice_mismatch")
				} else if live, ok := eventdata.Float(ev.Data["voice_liveness"]); ok && live < 0.4 {
					identityScore = math.Max(0, identityScore-15)
					riskFactors = append(riskFactors, "voice_mismatch")
				} else {
					identityScore = math.Min(100, identityScore+8)
				}
			} else {
				// Presence of a voice sample without server score — small credit only.
				identityScore = math.Min(100, identityScore+2)
			}

		case domain.EventTypePasskeyVerified:
			bound := false
			if ev.Data != nil {
				bound, _ = ev.Data["challenge_bound"].(bool)
			}
			if !bound {
				riskFactors = append(riskFactors, "client_passkey_ignored")
				continue
			}
			identityScore = math.Min(100, identityScore+12)
			riskFactors = append(riskFactors, "passkey_verified")

		case domain.EventTypeVoiceCloneRisk:
			if serverScored {
				if prob, ok := eventdata.Float(ev.Data["clone_probability"]); ok && prob > 0.5 {
					identityScore = math.Max(0, identityScore-25)
					riskFactors = append(riskFactors, "voice_mismatch")
				} else if prob, ok := eventdata.Float(ev.Data["probability"]); ok && prob > 0.5 {
					identityScore = math.Max(0, identityScore-25)
					riskFactors = append(riskFactors, "voice_mismatch")
				}
			}

		case domain.EventTypeWindowSwitch:
			windowSwitches++
			behaviorScore = math.Max(0, behaviorScore-8)

		case domain.EventTypeAIAssistanceSignal:
			if prob, ok := eventdata.Float(ev.Data["probability"]); ok {
				aiAssistanceProb = math.Max(aiAssistanceProb, prob)
				if prob > 0.6 {
					riskFactors = append(riskFactors, "ai_assistance_detected")
					behaviorScore = math.Max(0, behaviorScore-20)
				}
			}

		case domain.EventTypeSuspiciousActivity:
			if appName, ok := eventdata.String(ev.Data["application"]); ok && appName != "" {
				riskFactors = append(riskFactors, "external_application_detected: "+appName)
				behaviorScore = math.Max(0, behaviorScore-15)
			}
		}
	}

	if windowSwitches > 5 {
		riskFactors = append(riskFactors, "frequent_window_switching")
		aiAssistanceProb = math.Min(1.0, aiAssistanceProb+float64(windowSwitches)*0.04)
	}
	if windowSwitches > 0 {
		riskFactors = append(riskFactors, "window_switches_detected")
	}
	if windowSwitches <= 2 && (livenessPassed || faceMatchDone) {
		riskFactors = append(riskFactors, "low_window_switch")
	}

	if !faceMatchDone && !livenessPassed {
		riskFactors = append(riskFactors, "no_face_verification")
		identityScore = math.Max(0, identityScore-20)
	}
	if !voiceVerified {
		identityScore = math.Max(0, identityScore-5)
	}
	if livenessFailed {
		aiAssistanceProb = math.Min(1.0, aiAssistanceProb+0.2)
	}

	if len(events) == 0 {
		riskFactors = append(riskFactors, "insufficient_signals")
	}

	integrityScore := identityScore*0.40 + behaviorScore*0.35 + (1-aiAssistanceProb)*100*0.25
	integrityScore = math.Max(0, math.Min(100, integrityScore))

	recommendation := "pass"
	switch {
	case livenessFailed || integrityScore < 40 || aiAssistanceProb > 0.8:
		recommendation = "flag"
	case integrityScore < 65 || aiAssistanceProb > 0.5 || len(riskFactors) >= 3:
		recommendation = "review"
	}

	_ = session // reserved for type-specific thresholds

	return domain.InterviewIntegrityResult{
		IntegrityScore:          math.Round(integrityScore*10) / 10,
		AIAssistanceProbability: math.Round(aiAssistanceProb*1000) / 1000,
		IdentityConsistency:     math.Round(identityScore*10) / 10,
		RiskFactors:             unique(riskFactors),
		Recommendation:          recommendation,
	}
}

func trimConf(c float64) string {
	if c >= 0.94 {
		return "0.94"
	}
	if c >= 0.9 {
		return "0.90"
	}
	return "ok"
}

func unique(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}
