package interview

import (
	"math"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

// Evaluate computes an interview integrity score combining identity,
// AI assistance detection, and behavioral analysis.
func Evaluate(session *domain.Session, events []*domain.Event) domain.InterviewIntegrityResult {
	identityScore := 85.0       // start assuming identity is fine
	aiAssistanceProb := 0.05    // baseline AI assistance probability
	behaviorScore := 85.0
	var riskFactors []string

	windowSwitches := 0
	faceMatchDone := false
	voiceVerified := false

	for _, ev := range events {
		switch ev.Type {

		case domain.EventTypeFaceMatchCompleted:
			faceMatchDone = true
			if confidence, ok := ev.Data["confidence"].(float64); ok {
				if confidence < 0.7 {
					identityScore = math.Max(0, identityScore-30)
					riskFactors = append(riskFactors, "face_match_low_confidence")
				} else {
					identityScore = math.Min(100, identityScore+10)
				}
			}

		case domain.EventTypeVoiceVerified:
			voiceVerified = true
			if confidence, ok := ev.Data["confidence"].(float64); ok && confidence < 0.7 {
				identityScore = math.Max(0, identityScore-20)
				riskFactors = append(riskFactors, "voice_mismatch")
			}

		case domain.EventTypeWindowSwitch:
			windowSwitches++
			behaviorScore = math.Max(0, behaviorScore-8)

		case domain.EventTypeAIAssistanceSignal:
			if prob, ok := ev.Data["probability"].(float64); ok {
				aiAssistanceProb = math.Max(aiAssistanceProb, prob)
				if prob > 0.6 {
					riskFactors = append(riskFactors, "ai_assistance_detected")
					behaviorScore = math.Max(0, behaviorScore-20)
				}
			}

		case domain.EventTypeSuspiciousActivity:
			if appName, ok := ev.Data["application"].(string); ok && appName != "" {
				riskFactors = append(riskFactors, "external_application_detected: "+appName)
				behaviorScore = math.Max(0, behaviorScore-15)
			}
		}
	}

	// Penalise heavy window switching
	if windowSwitches > 5 {
		riskFactors = append(riskFactors, "frequent_window_switching")
		aiAssistanceProb = math.Min(1.0, aiAssistanceProb+float64(windowSwitches)*0.04)
	}
	if windowSwitches > 0 {
		riskFactors = append(riskFactors, "window_switches_detected")
	}

	if !faceMatchDone {
		riskFactors = append(riskFactors, "no_face_verification")
		identityScore = math.Max(0, identityScore-20)
	}
	if !voiceVerified {
		// Not critical, just lower confidence slightly
		identityScore = math.Max(0, identityScore-5)
	}

	// Compute overall integrity score
	integrityScore := identityScore*0.40 + behaviorScore*0.35 + (1-aiAssistanceProb)*100*0.25
	integrityScore = math.Max(0, math.Min(100, integrityScore))

	recommendation := "pass"
	switch {
	case integrityScore < 40 || aiAssistanceProb > 0.8:
		recommendation = "flag"
	case integrityScore < 65 || aiAssistanceProb > 0.5 || len(riskFactors) >= 3:
		recommendation = "review"
	}

	return domain.InterviewIntegrityResult{
		IntegrityScore:          math.Round(integrityScore*10) / 10,
		AIAssistanceProbability: math.Round(aiAssistanceProb*1000) / 1000,
		IdentityConsistency:     math.Round(identityScore*10) / 10,
		RiskFactors:             riskFactors,
		Recommendation:          recommendation,
	}
}
