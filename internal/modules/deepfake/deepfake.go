package deepfake

import (
	"bytes"
	"context"
	"encoding/json"
	"math"
	"net/http"
	"time"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

type mlDeepfakeRequest struct {
	AudioFeatures []float64 `json:"audio_features"`
	VideoFeatures []float64 `json:"video_features"`
	SessionID     string    `json:"session_id"`
}

type mlDeepfakeResponse struct {
	DeepfakeProbability float64 `json:"deepfake_probability"`
	Confidence          float64 `json:"confidence"`
}

// Evaluate computes a deepfake probability for the session.
// It first checks events for embedded signals, then optionally calls the ML service.
func Evaluate(ctx context.Context, session *domain.Session, events []*domain.Event, mlServiceURL string) domain.DeepfakeResult {
	// Check if deepfake signals are already in the event stream
	var maxDeepfakeProb float64
	var mlCalled bool

	for _, ev := range events {
		if ev.Type == domain.EventTypeDeepfakeDetected {
			if prob, ok := ev.Data["probability"].(float64); ok {
				maxDeepfakeProb = math.Max(maxDeepfakeProb, prob)
				mlCalled = true
			}
		}
		// Extract audio/video feature arrays if present
		if ev.Type == domain.EventTypeFaceMatchCompleted || ev.Type == domain.EventTypeVoiceVerified {
			if features, ok := ev.Data["ml_features"].([]float64); ok && len(features) > 0 {
				result := callMLService(ctx, mlServiceURL, session.ID, features, nil)
				if result != nil {
					maxDeepfakeProb = math.Max(maxDeepfakeProb, result.DeepfakeProbability)
					mlCalled = true
				}
			}
		}
	}

	// If no ML calls were possible, use heuristic from available signals
	if !mlCalled {
		maxDeepfakeProb = heuristicEstimate(events)
	}

	status := classifyDeepfake(maxDeepfakeProb)
	confidence := 0.85
	if !mlCalled {
		confidence = 0.55 // lower confidence for heuristic
	}

	return domain.DeepfakeResult{
		DeepfakeProbability: math.Round(maxDeepfakeProb*1000) / 1000,
		Confidence:          confidence,
		Status:              status,
	}
}

func callMLService(ctx context.Context, baseURL, sessionID string, videoFeatures, audioFeatures []float64) *mlDeepfakeResponse {
	if baseURL == "" {
		return nil
	}

	reqBody := mlDeepfakeRequest{
		SessionID:     sessionID,
		VideoFeatures: videoFeatures,
		AudioFeatures: audioFeatures,
	}
	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil
	}

	httpClient := &http.Client{Timeout: 3 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/ml/deepfake", bytes.NewReader(body))
	if err != nil {
		return nil
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil
	}

	var result mlDeepfakeResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil
	}
	return &result
}

func heuristicEstimate(events []*domain.Event) float64 {
	prob := 0.05 // default: likely real
	for _, ev := range events {
		switch ev.Type {
		case domain.EventTypeDeepfakeDetected:
			prob = math.Min(1.0, prob+0.5)
		case domain.EventTypeSuspiciousActivity:
			if _, ok := ev.Data["video_artifact"].(bool); ok {
				prob = math.Min(1.0, prob+0.2)
			}
		}
	}
	return prob
}

func classifyDeepfake(prob float64) string {
	switch {
	case prob < 0.2:
		return "likely_real"
	case prob < 0.6:
		return "suspicious"
	default:
		return "likely_deepfake"
	}
}


