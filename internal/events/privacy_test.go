package events

import (
	"testing"

	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/security"
)

func TestNeedsBiometricConsent(t *testing.T) {
	if !NeedsBiometricConsent(domain.EventTypeFaceFrame) {
		t.Fatal("face_frame should require consent")
	}
	if NeedsBiometricConsent(domain.EventTypeWindowSwitch) {
		t.Fatal("window_switch is not biometric")
	}
}

func TestSanitizeStripsRawMedia(t *testing.T) {
	data := map[string]interface{}{
		"image_b64":   "data:image/jpeg;base64,xxxx",
		"audio_pcm":   []float64{0.1, 0.2},
		"ml_features": []float64{0.1, 0.2, 0.3},
		"consent":     true,
	}
	out := SanitizeBiometricData(data, nil)
	if _, ok := out["image_b64"]; ok {
		t.Fatal("image_b64 must not be stored")
	}
	if _, ok := out["audio_pcm"]; ok {
		t.Fatal("audio_pcm must not be stored")
	}
	if _, ok := out["ml_features"]; !ok {
		t.Fatal("features stay when encryptor is nil")
	}
}

func TestSanitizeEncryptsFeatures(t *testing.T) {
	enc, err := security.NewEncryptor(security.DeriveKey("test-encryption-key"))
	if err != nil {
		t.Fatal(err)
	}
	data := map[string]interface{}{"ml_features": []float64{1, 2, 3}}
	out := SanitizeBiometricData(data, enc)
	if _, ok := out["ml_features"]; ok {
		t.Fatal("plaintext features should be removed")
	}
	cipher, ok := out["ml_features_enc"].(string)
	if !ok || cipher == "" {
		t.Fatal("expected ml_features_enc")
	}
	plain, err := enc.Decrypt(cipher)
	if err != nil {
		t.Fatal(err)
	}
	if string(plain) == "" {
		t.Fatal("decrypt empty")
	}
}
