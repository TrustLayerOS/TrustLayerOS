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
// fake high-trust pass.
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
		switch ev.Type {

		case domain.EventTypeFaceMatchCompleted:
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
			livenessPassed = true
			identityScore = math.Min(100, identityScore+18)
			if challenge, ok := eventdata.String(ev.Data["challenge"]); ok && challenge != "" {
				riskFactors = append(riskFactors, "liveness_passed")
			} else {
				riskFactors = append(riskFactors, "liveness_passed")
			}

		case domain.EventTypeLivenessFailed:
			livenessFailed = true
			identityScore = math.Max(0, identityScore-35)
			riskFactors = append(riskFactors, "liveness_failed")

		case domain.EventTypeVoiceVerified, domain.EventTypeVoiceLiveness:
			voiceVerified = true
			if confidence, ok := eventdata.Float(ev.Data["confidence"]); ok && confidence < 0.7 {
				identityScore = math.Max(0, identityScore-20)
				riskFactors = append(riskFactors, "voice_mismatch")
			} else {
				identityScore = math.Min(100, identityScore+8)
			}

		case domain.EventTypeVoiceCloneRisk:
			if prob, ok := eventdata.Float(ev.Data["probability"]); ok && prob > 0.5 {
				identityScore = math.Max(0, identityScore-25)
				riskFactors = append(riskFactors, "voice_mismatch")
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
