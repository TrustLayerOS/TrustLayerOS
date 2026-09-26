package deepfake

import (
	"math"
	"testing"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

func sine(hz float64, sr int, seconds float64) []float64 {
	n := int(seconds * float64(sr))
	out := make([]float64, n)
	for i := range out {
		t := float64(i) / float64(sr)
		out[i] = math.Sin(2 * math.Pi * hz * t)
	}
	return out
}

func TestPhonePCMMatches16kEnrollment(t *testing.T) {
	enroll := sine(440, 16000, 0.4)
	phone := sine(440, 8000, 0.4)
	events := []*domain.Event{
		{Type: domain.EventTypeSpeakerReference, Data: map[string]interface{}{
			"audio_pcm": enroll, "sample_rate": 16000.0, "consent": true,
		}},
		{Type: domain.EventTypeVoiceLiveness, Data: map[string]interface{}{
			"audio_pcm": phone, "sample_rate": 8000.0, "consent": true,
		}},
	}
	got := Evaluate(nil, &domain.Session{ID: "s"}, events, nil)
	if got.SpeakerMatch == nil {
		t.Fatal("speaker_match should be set when enrollment and probe exist")
	}
	if *got.SpeakerMatch < 0.72 {
		t.Fatalf("8 kHz tone should match its 16 kHz copy, got %v reasons %v", *got.SpeakerMatch, got.Reasons)
	}
	if !containsReason(got.Reasons, SpeakerImpl) {
		t.Fatalf("reasons %v", got.Reasons)
	}
	if !containsReason(got.Reasons, "phone_resampled") {
		t.Fatal("expected phone_resampled")
	}
}

func TestDifferentTonesMismatch(t *testing.T) {
	events := []*domain.Event{
		{Type: domain.EventTypeSpeakerReference, Data: map[string]interface{}{
			"audio_pcm": sine(200, 16000, 0.4), "sample_rate": 16000.0,
		}},
		{Type: domain.EventTypeVoiceLiveness, Data: map[string]interface{}{
			"audio_pcm": sine(3000, 16000, 0.4), "sample_rate": 16000.0,
		}},
	}
	got := Evaluate(nil, nil, events, nil)
	if got.SpeakerMatch == nil || *got.SpeakerMatch >= 0.72 {
		t.Fatalf("different tones should mismatch, got %v", got.SpeakerMatch)
	}
	if !containsReason(got.Reasons, "speaker_mismatch") {
		t.Fatalf("reasons %v", got.Reasons)
	}
}

func TestStaticFramesAndScreenEdge(t *testing.T) {
	events := []*domain.Event{
		{Type: domain.EventTypeFaceFrame, Data: map[string]interface{}{
			"frame_hash": "abc", "repeated_frame": false, "screen_edge": 0.2,
		}},
		{Type: domain.EventTypeFaceFrame, Data: map[string]interface{}{
			"frame_hash": "abc", "repeated_frame": true, "screen_edge": 0.8,
		}},
	}
	got := Evaluate(nil, nil, events, nil)
	if got.ReplayRisk < 0.84 {
		t.Fatalf("replay %v", got.ReplayRisk)
	}
	if !containsReason(got.Reasons, "static_frames") || !containsReason(got.Reasons, "screen_replay") {
		t.Fatalf("reasons %v", got.Reasons)
	}
}
