package events

import (
	"encoding/json"
	"fmt"

	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/security"
)

// NeedsBiometricConsent is true for face / voice / liveness / identity media payloads.
func NeedsBiometricConsent(t domain.EventType) bool {
	switch t {
	case domain.EventTypeFaceFrame,
		domain.EventTypeFaceReference,
		domain.EventTypeVoiceLiveness,
		domain.EventTypeVoiceCloneRisk,
		domain.EventTypeLivenessStarted,
		domain.EventTypeLivenessPassed,
		domain.EventTypeLivenessFailed,
		domain.EventTypeFaceMatchCompleted,
		domain.EventTypeVoiceVerified,
		domain.EventTypeSpeakerReference,
		domain.EventTypeDeepfakeDetected:
		return true
	default:
		return false
	}
}

// EventConsentAttested is true when the client sent consent: true on the event.
// This is UX only — authorizeAndMinimize must not treat it as a stored grant when
// a consent service is configured.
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

// ClientAuthScoreKeys are forgeable authenticity fields stripped on ingest unless
// written by the server ML annotator (server_scored=true).
var ClientAuthScoreKeys = []string{
	"probability",
	"deepfake_probability",
	"clone_probability",
	"liveness_score",
	"liveness_passed",
	"replay_risk",
	"voice_liveness",
	"confidence",
}

// StripClientAuthScores removes client-supplied authenticity scores so only
// server ML annotation can set them.
func StripClientAuthScores(data map[string]interface{}) {
	if data == nil {
		return
	}
	if server, _ := data["server_scored"].(bool); server {
		return
	}
	for _, k := range ClientAuthScoreKeys {
		delete(data, k)
	}
}

// SanitizeBiometricData drops raw AV and encrypts any retained feature vectors.
// Mutates and returns data.
func SanitizeBiometricData(data map[string]interface{}, enc *security.Encryptor) (map[string]interface{}, error) {
	if data == nil {
		return map[string]interface{}{}, nil
	}
	delete(data, "image_b64")
	delete(data, "audio_b64")
	delete(data, "audio_pcm")

	if err := encryptBiometricFeatures(data, enc); err != nil {
		return nil, err
	}
	return data, nil
}

func encryptBiometricFeatures(data map[string]interface{}, enc *security.Encryptor) error {
	feats, ok := data["ml_features"]
	if !ok || feats == nil {
		return nil
	}
	if enc == nil {
		return fmt.Errorf("biometric feature encryption is unavailable")
	}
	raw, err := json.Marshal(feats)
	if err != nil {
		return fmt.Errorf("marshalling biometric features: %w", err)
	}
	cipher, err := enc.Encrypt(raw)
	if err != nil {
		return fmt.Errorf("encrypting biometric features: %w", err)
	}
	delete(data, "ml_features")
	data["ml_features_enc"] = cipher
	return nil
}
