package mlclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Client calls the TrustLayer ML service. Empty BaseURL disables remote calls.
type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client

	mu           sync.Mutex
	failures     int
	openUntil    time.Time
	failureLimit int
	cooldown     time.Duration
}

func New(baseURL string) *Client {
	return &Client{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 20 * time.Second,
		},
		failureLimit: 5,
		cooldown:     30 * time.Second,
	}
}

// WithToken sets the shared secret sent as X-TrustLayer-ML-Token.
func (c *Client) WithToken(token string) *Client {
	if c != nil {
		c.Token = token
	}
	return c
}

// WithCircuitBreaker overrides open-after-N-failures and cooldown.
func (c *Client) WithCircuitBreaker(failureLimit int, cooldown time.Duration) *Client {
	if c == nil {
		return c
	}
	if failureLimit > 0 {
		c.failureLimit = failureLimit
	}
	if cooldown > 0 {
		c.cooldown = cooldown
	}
	return c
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
	TemporalRisk        float64  `json:"temporal_risk"`
	LipSyncRisk         float64  `json:"lip_sync_risk"`
	Reasons             []string `json:"reasons"`
	Implementation      string   `json:"implementation"`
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
	FaceFound     bool     `json:"face_found"`
}

type FaceMatchRequest struct {
	SessionID    string `json:"session_id"`
	ReferenceB64 string `json:"reference_b64"`
	ProbeB64     string `json:"probe_b64"`
}

type FaceMatchResponse struct {
	FaceFound      bool     `json:"face_found"`
	Similarity     *float64 `json:"similarity"`
	Matched        *bool    `json:"matched"`
	Reasons        []string `json:"reasons"`
	Implementation string   `json:"implementation"`
}

type VoiceRequest struct {
	SessionID     string    `json:"session_id"`
	AudioFeatures []float64 `json:"audio_features"`
	AudioB64      string    `json:"audio_b64,omitempty"`
	AudioPCM      []float64 `json:"audio_pcm,omitempty"`
	SampleRate    int       `json:"sample_rate,omitempty"`
}

type VoiceResponse struct {
	CloneProbability    float64   `json:"clone_probability"`
	LivenessProbability float64   `json:"liveness_probability"`
	Confidence          float64   `json:"confidence"`
	Reasons             []string  `json:"reasons"`
	Implementation      string    `json:"implementation"`
	SpeakerEmbedding    []float64 `json:"speaker_embedding,omitempty"`
	SpeakerImpl         string    `json:"speaker_impl,omitempty"`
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

func (c *Client) FaceMatch(ctx context.Context, req FaceMatchRequest) (*FaceMatchResponse, error) {
	var out FaceMatchResponse
	if err := c.post(ctx, "/ml/face-match", req, &out); err != nil {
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

func (c *Client) circuitOpen() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Now().Before(c.openUntil) {
		return fmt.Errorf("ml circuit open until %s", c.openUntil.UTC().Format(time.RFC3339))
	}
	return nil
}

func (c *Client) recordSuccess() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.failures = 0
	c.openUntil = time.Time{}
}

// RuntimeReport is GET /ready on the ML service. ML down is a normal result.
type RuntimeReport struct {
	ML       string `json:"ml"`
	Status   string `json:"status"`
	Provider string `json:"provider,omitempty"`
	Voice    string `json:"voice"`
	Models   struct {
		Face      bool `json:"face"`
		Deepfake  bool `json:"deepfake"`
		Liveness  bool `json:"liveness"`
		Voice     bool `json:"voice"`
		FaceEmbed bool `json:"face_embed"`
		Speaker   bool `json:"speaker"`
	} `json:"models"`
}

// Ready probes ML /ready with a short timeout and does not trip the scoring circuit.
func (c *Client) Ready(ctx context.Context) RuntimeReport {
	out := RuntimeReport{ML: "down", Status: "down", Voice: "degraded"}
	if c == nil || strings.TrimSpace(c.BaseURL) == "" {
		return out
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(c.BaseURL, "/")+"/ready", nil)
	if err != nil {
		return out
	}
	if c.Token != "" {
		req.Header.Set("X-TrustLayer-ML-Token", c.Token)
	}
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return out
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var parsed struct {
		Status   string `json:"status"`
		Provider string `json:"provider"`
		Models   struct {
			Face      bool `json:"face"`
			Deepfake  bool `json:"deepfake"`
			Liveness  bool `json:"liveness"`
			Voice     bool `json:"voice"`
			FaceEmbed bool `json:"face_embed"`
			Speaker   bool `json:"speaker"`
		} `json:"models"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil && resp.StatusCode >= 500 {
		return out
	}
	out.ML = "up"
	out.Status = parsed.Status
	if out.Status == "" {
		out.Status = "degraded"
	}
	if resp.StatusCode >= 500 {
		out.Status = "down"
	}
	out.Provider = parsed.Provider
	out.Models = parsed.Models
	if parsed.Models.Voice {
		out.Voice = "loaded"
	} else {
		out.Voice = "degraded"
	}
	return out
}

func (c *Client) recordFailure() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.failures++
	if c.failures >= c.failureLimit {
		c.openUntil = time.Now().Add(c.cooldown)
		c.failures = 0
	}
}

func (c *Client) post(ctx context.Context, path string, body, dest interface{}) error {
	if !c.enabled() {
		return fmt.Errorf("ml client disabled")
	}
	if err := c.circuitOpen(); err != nil {
		return err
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
	if c.Token != "" {
		httpReq.Header.Set("X-TrustLayer-ML-Token", c.Token)
	}
	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		c.recordFailure()
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		c.recordFailure()
		return fmt.Errorf("ml %s: status %d", path, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(dest); err != nil {
		c.recordFailure()
		return err
	}
	c.recordSuccess()
	return nil
}
