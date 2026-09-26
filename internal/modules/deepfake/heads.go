package deepfake

import (
	"math"

	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/eventdata"
)

// temporalRisk is the larger of a frame-to-frame score jump and a frozen-frame flag.
// temporalDelta is the client feature at index 26. Nil means the feature was absent.
func temporalRisk(scores []float64, temporalDelta *float64) float64 {
	risk := 0.0
	for i := 1; i < len(scores); i++ {
		jump := math.Abs(scores[i] - scores[i-1])
		if jump > risk {
			risk = jump
		}
	}
	if temporalDelta != nil && *temporalDelta < 0.02 {
		if risk < 0.72 {
			risk = 0.72
		}
	}
	return risk
}

// lipSyncRisk is a heuristic, not a mouth-audio network.
// A high clone score on a face the image head calls real is the signal.
func lipSyncRisk(face, voice float64) float64 {
	if voice >= 0.35 && face < 0.35 {
		return voice
	}
	if face >= 0.5 && voice >= 0.5 {
		return (face + voice) / 2
	}
	return 0
}

// frozenFlowRisk raises risk when consecutive frames barely change.
// A negative flow means the client did not send flow_energy.
func frozenFlowRisk(minFlow float64, sawFlow bool, frameCount int) float64 {
	if !sawFlow || frameCount < 2 {
		return 0
	}
	if minFlow < 0.02 {
		return 0.72
	}
	return 0
}

// avSyncRisk compares mouth-band motion with audio energy.
// Missing either signal returns 0. This is not a landmark network.
func avSyncRisk(mouth, audio float64, saw bool) float64 {
	if !saw {
		return 0
	}
	if audio >= 0.15 && mouth < 0.04 {
		return math.Min(1, 0.55+audio)
	}
	if audio < 0.05 && mouth >= 0.2 {
		return math.Min(1, 0.45+mouth)
	}
	return 0
}

func flowWindow(events []*domain.Event) (minFlow float64, saw bool, frames int) {
	minFlow = 1
	for _, ev := range events {
		if ev == nil || ev.Data == nil || ev.Type != domain.EventTypeFaceFrame {
			continue
		}
		frames++
		flow, ok := eventdata.Float(ev.Data["flow_energy"])
		if !ok {
			continue
		}
		saw = true
		if flow < minFlow {
			minFlow = flow
		}
	}
	return minFlow, saw, frames
}

func syncEnergies(events []*domain.Event) (mouth, audio float64, saw bool) {
	var mouthSum float64
	var mouthN int
	var audioSum float64
	var audioN int
	for _, ev := range events {
		if ev == nil || ev.Data == nil {
			continue
		}
		switch ev.Type {
		case domain.EventTypeFaceFrame:
			if v, ok := eventdata.Float(ev.Data["mouth_energy"]); ok {
				mouthSum += v
				mouthN++
			}
		case domain.EventTypeVoiceLiveness, domain.EventTypeVoiceCloneRisk:
			if v, ok := eventdata.Float(ev.Data["audio_energy"]); ok {
				audioSum += v
				audioN++
			}
		}
	}
	if mouthN == 0 || audioN == 0 {
		return 0, 0, false
	}
	return mouthSum / float64(mouthN), audioSum / float64(audioN), true
}
