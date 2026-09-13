package mlclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Client calls the TrustLayer ML service. Empty BaseURL disables remote calls.
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

func New(baseURL string) *Client {
	return &Client{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

type DeepfakeRequest struct {
	SessionID     string    `json:"session_id"`
	AudioFeatures []float64 `json:"audio_features"`
	VideoFeatures []float64 `json:"video_features"`
	ImageB64      string    `json:"image_b64,omitempty"`
	AudioB64      string    `json:"audio_b64,omitempty"`
	AudioPCM      []float64 `json:"audio_pcm,omitempty"`
	SampleRate    int       `json:"sample_rate,omitempty"`
}

type DeepfakeResponse struct {
	DeepfakeProbability float64  `json:"deepfake_probability"`
	Confidence          float64  `json:"confidence"`
	Status              string   `json:"status"`
	ReplayRisk          float64  `json:"replay_risk"`
	Reasons             []string `json:"reasons"`
}

type LivenessRequest struct {
	SessionID     string                 `json:"session_id"`
	Challenge     string                 `json:"challenge"`
	Motion        map[string]interface{} `json:"motion"`
	VideoFeatures []float64              `json:"video_features"`
	PassedClient  bool                   `json:"passed_client"`
	ImageB64      string                 `json:"image_b64,omitempty"`
}

type LivenessResponse struct {
	LivenessScore float64  `json:"liveness_score"`
	Passed        bool     `json:"passed"`
	ReplayRisk    float64  `json:"replay_risk"`
	Confidence    float64  `json:"confidence"`
	Reasons       []string `json:"reasons"`
}

type VoiceRequest struct {
	SessionID     string    `json:"session_id"`
	AudioFeatures []float64 `json:"audio_features"`
	AudioB64      string    `json:"audio_b64,omitempty"`
	AudioPCM      []float64 `json:"audio_pcm,omitempty"`
	SampleRate    int       `json:"sample_rate,omitempty"`
}

type VoiceResponse struct {
	CloneProbability    float64  `json:"clone_probability"`
	LivenessProbability float64  `json:"liveness_probability"`
	Confidence          float64  `json:"confidence"`
	Reasons             []string `json:"reasons"`
}

func (c *Client) enabled() bool {
	return c != nil && c.BaseURL != ""
}

func (c *Client) Deepfake(ctx context.Context, req DeepfakeRequest) (*DeepfakeResponse, error) {
	var out DeepfakeResponse
	if err := c.post(ctx, "/ml/deepfake", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) Liveness(ctx context.Context, req LivenessRequest) (*LivenessResponse, error) {
	var out LivenessResponse
	if err := c.post(ctx, "/ml/liveness", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) Voice(ctx context.Context, req VoiceRequest) (*VoiceResponse, error) {
	var out VoiceResponse
	if err := c.post(ctx, "/ml/voice", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) post(ctx context.Context, path string, body, dest interface{}) error {
	if !c.enabled() {
		return fmt.Errorf("ml client disabled")
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+path, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ml %s: status %d", path, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(dest)
}
