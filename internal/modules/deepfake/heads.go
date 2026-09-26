package deepfake

import "math"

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
