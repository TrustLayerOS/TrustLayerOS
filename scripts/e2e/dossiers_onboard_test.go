package e2e

import (
	"net/http"
	"testing"
)

// TestDossiersOnboardVideoCheck mirrors a fintech Onboard video step:
// IDV already passed → face + voice + liveness → complete → risk bucket.
func TestDossiersOnboardVideoCheck(t *testing.T) {
	skipUnlessE2E(t)
	c := newAPI(publicKey())

	sid := createSession(t, c, "user_verification", []string{"deepfake", "interview", "bot"}, map[string]any{
		"partner":      "dossiers",
		"product":      "onboard",
		"idv_passed":   true,
		"idv_provider": "dossiers",
		"scene":        "video_check",
	})

	code, challengeBody := c.do(t, "POST", "/v1/sessions/"+sid+"/liveness/challenge", map[string]any{
		"count": 3,
	})
	if code != http.StatusOK && code != http.StatusCreated {
		t.Fatalf("liveness challenge: %d %#v", code, challengeBody)
	}
	var challengeID, challengeAction string
	if list, ok := challengeBody["challenges"].([]any); ok && len(list) > 0 {
		if row, ok := list[0].(map[string]any); ok {
			challengeID, _ = row["challenge_id"].(string)
			challengeAction, _ = row["action"].(string)
		}
	}
	if challengeID == "" {
		t.Fatalf("missing challenge_id: %#v", challengeBody)
	}

	sendEvent(t, c, sid, "face_frame", map[string]any{
		"consent":     true,
		"image_b64":   tinyJPEG,
		"ml_features": frameFeatures(0.12),
	})
	sendEvent(t, c, sid, "liveness_challenge_passed", map[string]any{
		"consent":       true,
		"challenge_id":  challengeID,
		"challenge":     challengeAction,
		"passed_client": true,
		"image_b64":     tinyJPEG,
	})
	sendEvent(t, c, sid, "voice_liveness", map[string]any{
		"consent":      true,
		"audio_pcm":    tonePCM(16000, 0.25),
		"sample_rate":  16000,
		"audio_energy": 0.12,
	})

	code, result := c.do(t, "POST", "/v1/sessions/"+sid+"/complete", nil)
	if code != http.StatusOK {
		t.Fatalf("complete: %d %#v", code, result)
	}

	rec, _ := result["recommendation"].(string)
	if rec == "" {
		t.Fatalf("missing recommendation: %#v", result)
	}

	modules, _ := result["modules"].(map[string]any)
	deepfake, _ := modules["deepfake"].(map[string]any)
	impl, _ := deepfake["implementation"].(string)
	if impl == "heuristic_fallback" {
		t.Fatalf("ML did not score media (implementation=heuristic_fallback); staging not demo-ready: %#v", deepfake)
	}

	onboardRisk := mapOnboardRisk(rec)
	t.Logf("dossiers onboard session=%s recommendation=%s onboard_risk=%s deepfake_impl=%s deepfake_risk=%v",
		sid, rec, onboardRisk, impl, result["deepfake_risk"])

	if prov, ok := result["field_provenance"].([]any); ok {
		for _, raw := range prov {
			row, _ := raw.(map[string]any)
			field, _ := row["field"].(string)
			source, _ := row["source"].(string)
			if (field == "deepfake_risk" || field == "modules.deepfake") && source == "heuristic_fallback" {
				t.Fatalf("field_provenance marks deepfake heuristic_fallback: %#v", row)
			}
		}
	}
}

func mapOnboardRisk(recommendation string) string {
	switch recommendation {
	case "allow", "monitor":
		return "low"
	case "verify", "review":
		return "medium"
	case "restrict", "block":
		return "high"
	default:
		return "medium"
	}
}
