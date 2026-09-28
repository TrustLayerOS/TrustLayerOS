package events

import (
	"fmt"
	"strconv"
	"strings"
)

// PublicData copies event data without raw media blobs.
func PublicData(data map[string]interface{}) map[string]interface{} {
	if data == nil {
		return map[string]interface{}{}
	}
	out := make(map[string]interface{}, len(data))
	for k, v := range data {
		switch k {
		case "image_b64", "audio_b64", "audio_pcm":
			continue
		default:
			out[k] = v
		}
	}
	return out
}

// Summarize is a one-line description after raw PCM and images are gone.
func Summarize(eventType string, data map[string]interface{}) string {
	if data == nil {
		data = map[string]interface{}{}
	}
	switch eventType {
	case "voice_liveness", "voice_clone_risk", "voice_verified":
		parts := []string{"voice window scored"}
		if sr, ok := number(data["sample_rate"]); ok {
			parts = append(parts, fmt.Sprintf("sample_rate %d", int(sr)))
		}
		if en, ok := number(data["audio_energy"]); ok {
			parts = append(parts, fmt.Sprintf("energy %.3f", en))
		}
		if _, ok := data["ml_features_enc"]; ok {
			parts = append(parts, "features encrypted")
		}
		return strings.Join(parts, " · ")
	case "face_frame":
		msg := "face frame scored"
		if _, ok := data["ml_features_enc"]; ok {
			msg += " · features encrypted"
		}
		return msg
	case "mouse_activity", "typing_pattern", "suspicious_activity":
		if sigs := signalNames(data); sigs != "" {
			return sigs
		}
		return eventType
	case "custom":
		if v, ok := data["permission_violation"].(string); ok && v != "" {
			return "permission violation: " + v
		}
		action, _ := data["action"].(string)
		page, _ := data["page"].(string)
		if action != "" || page != "" {
			return strings.TrimSpace(action + " " + page)
		}
		if data["agent_id"] != nil {
			return "agent identity declared"
		}
		return "custom event"
	default:
		if sigs := signalNames(data); sigs != "" {
			return sigs
		}
		if _, ok := data["ml_features_enc"]; ok {
			return eventType + " scored"
		}
		return eventType
	}
}

func signalNames(data map[string]interface{}) string {
	var names []string
	for _, key := range []string{"automation_framework", "webdriver", "robotic", "scope_exceeded"} {
		if b, ok := data[key].(bool); ok && b {
			names = append(names, key)
		}
	}
	if v, ok := data["permission_violation"].(string); ok && v != "" {
		names = append(names, "permission_violation")
	}
	return strings.Join(names, ", ")
}

func number(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case jsonNumber:
		f, err := n.Float64()
		return f, err == nil
	case string:
		f, err := strconv.ParseFloat(n, 64)
		return f, err == nil
	default:
		return 0, false
	}
}

// jsonNumber is the encoding/json number type without importing it twice in tests.
type jsonNumber interface {
	Float64() (float64, error)
}
