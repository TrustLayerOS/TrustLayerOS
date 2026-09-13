package events

import (
	"encoding/json"

	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/security"
)

// NeedsBiometricConsent is true for face / voice / liveness payloads.
func NeedsBiometricConsent(t domain.EventType) bool {
	switch t {
	case domain.EventTypeFaceFrame,
		domain.EventTypeVoiceLiveness,
		domain.EventTypeVoiceCloneRisk,
		domain.EventTypeLivenessStarted,
		domain.EventTypeLivenessPassed,
		domain.EventTypeLivenessFailed:
		return true
	default:
		return false
	}
}

// EventConsentAttested is true when the client sent consent: true on the event.
func EventConsentAttested(data map[string]interface{}) bool {
	if data == nil {
		return false
	}
	v, ok := data["consent"]
	if !ok {
		return false
	}
	b, ok := v.(bool)
	return ok && b
}

// SanitizeBiometricData drops raw AV and optionally encrypts feature vectors.
// Mutates and returns data.
func SanitizeBiometricData(data map[string]interface{}, enc *security.Encryptor) map[string]interface{} {
	if data == nil {
		return map[string]interface{}{}
	}
	delete(data, "image_b64")
	delete(data, "audio_b64")
	delete(data, "audio_pcm")

	if enc == nil {
		return data
	}
	feats, ok := data["ml_features"]
	if !ok || feats == nil {
		return data
	}
	raw, err := json.Marshal(feats)
	if err != nil {
		return data
	}
	cipher, err := enc.Encrypt(raw)
	if err != nil {
		return data
	}
	delete(data, "ml_features")
	data["ml_features_enc"] = cipher
	return data
}
