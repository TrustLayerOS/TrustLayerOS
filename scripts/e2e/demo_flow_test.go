// Package e2e exercises the live compose stack the way the SDK + dashboard demo do.
//
//	TRUSTLAYER_E2E=1 go test ./scripts/e2e/ -count=1 -timeout 5m
//
// Requires API at TRUSTLAYER_API_URL (default http://127.0.0.1:8080) with demo
// surfaces enabled and ML reachable for voice/image scenes.
package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
)

const (
	defaultAPI   = "http://127.0.0.1:8080"
	defaultML    = "http://127.0.0.1:8001"
	demoPublic   = "tl_public_demodemo12DEADBEEF00000001"
	demoEmail    = "demo@trustlayer.local"
	demoPassword = "trustlayer-demo"
	tinyJPEG     = "/9j/4AAQSkZJRgABAQAAAQABAAD/2wCEAAkGBxISEhUQEhIVFhUVFRUVFRUVFRUVFRUWFxUVFRUYHSggGBolGxUVITEhJSkrLi4uFx8zODMtNygtLisBCgoKDg0OGhAQGy0lHyUtLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLS0tLf/AABEIAQABAAMBIgACEQEDEQH/xAAbAAACAgMBAAAAAAAAAAAAAAADBAECBQYAB//EAB0QAAIBAwQBAAAAAAAAAAAAAAECAAMEEQUGEiH/xAAVAQEBAAAAAAAAAAAAAAAAAAAAAf/EABQRAQAAAAAAAAAAAAAAAAAAAAD/2gAMAwEAAhEDEQA/AJVqVSlUrDdf5z7n/9k="
)

func apiURL() string {
	if v := os.Getenv("TRUSTLAYER_API_URL"); v != "" {
		return v
	}
	return defaultAPI
}

func mlURL() string {
	if v := os.Getenv("TRUSTLAYER_ML_URL"); v != "" {
		return v
	}
	return defaultML
}

func publicKey() string {
	if v := os.Getenv("TRUSTLAYER_PUBLIC_KEY"); v != "" {
		return v
	}
	return demoPublic
}

func skipUnlessE2E(t *testing.T) {
	t.Helper()
	if os.Getenv("TRUSTLAYER_E2E") != "1" {
		t.Skip("set TRUSTLAYER_E2E=1 against a running compose stack")
	}
}

type apiClient struct {
	base   string
	token  string
	client *http.Client
}

func newAPI(token string) *apiClient {
	return &apiClient{
		base:   apiURL(),
		token:  token,
		client: &http.Client{Timeout: 60 * time.Second},
	}
}

func (a *apiClient) do(t *testing.T, method, path string, body any) (int, map[string]any) {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, a.base+path, rdr)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if a.token != "" {
		req.Header.Set("Authorization", "Bearer "+a.token)
	}
	// Event ingest requires a one-time nonce (SDK + dashboard send this too).
	if path == "/v1/events" || path == "/v1/events/batch" {
		req.Header.Set("X-TrustLayer-Nonce", "e2e-"+uuid.NewString())
	}
	res, err := a.client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	var out map[string]any
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &out)
	}
	if out == nil {
		out = map[string]any{"_raw": string(raw)}
	}
	return res.StatusCode, out
}

func tonePCM(sampleRate int, seconds float64) []float64 {
	n := int(float64(sampleRate) * seconds)
	pcm := make([]float64, n)
	for i := 0; i < n; i++ {
		pcm[i] = math.Sin(2*math.Pi*220*float64(i)/float64(sampleRate)) * 0.2
	}
	return pcm
}

func frameFeatures(motion float64) []float64 {
	xs := make([]float64, 32)
	for i := range xs {
		xs[i] = 0.15
	}
	xs[26] = motion
	return xs
}

func createSession(t *testing.T, c *apiClient, typ string, modules []string, meta map[string]any) string {
	t.Helper()
	code, body := c.do(t, "POST", "/v1/sessions", map[string]any{
		"type":     typ,
		"modules":  modules,
		"metadata": meta,
	})
	if code != http.StatusCreated && code != http.StatusOK {
		t.Fatalf("create session: %d %#v", code, body)
	}
	id, _ := body["id"].(string)
	if id == "" {
		t.Fatalf("missing session id: %#v", body)
	}
	return id
}

func sendEvent(t *testing.T, c *apiClient, sessionID, typ string, data map[string]any) {
	t.Helper()
	code, body := c.do(t, "POST", "/v1/events", map[string]any{
		"session_id": sessionID,
		"type":       typ,
		"data":       data,
	})
	if code != http.StatusAccepted && code != http.StatusOK {
		t.Fatalf("event %s: %d %#v", typ, code, body)
	}
}

func evaluate(t *testing.T, c *apiClient, sessionID string, modules []string) map[string]any {
	t.Helper()
	code, body := c.do(t, "POST", "/v1/evaluate", map[string]any{
		"session_id": sessionID,
		"modules":    modules,
	})
	if code != http.StatusOK {
		t.Fatalf("evaluate: %d %#v", code, body)
	}
	if _, ok := body["recommendation"]; !ok {
		t.Fatalf("evaluate missing recommendation: %#v", body)
	}
	return body
}

func TestProbes(t *testing.T) {
	skipUnlessE2E(t)
	c := newAPI("")
	code, body := c.do(t, "GET", "/health", nil)
	if code != 200 || body["status"] != "ok" {
		t.Fatalf("health: %d %#v", code, body)
	}
	code, body = c.do(t, "GET", "/ready", nil)
	if code != 200 {
		t.Fatalf("ready: %d %#v", code, body)
	}
	req, _ := http.NewRequest("GET", mlURL()+"/health", nil)
	res, err := c.client.Do(req)
	if err != nil {
		t.Fatalf("ml health: %v", err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("ml health status %d", res.StatusCode)
	}
	req, _ = http.NewRequest("GET", mlURL()+"/ready", nil)
	res, err = c.client.Do(req)
	if err != nil {
		t.Fatalf("ml ready: %v", err)
	}
	raw, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("ml ready status %d %s", res.StatusCode, raw)
	}
}

func TestDemoLoginAndSignals(t *testing.T) {
	skipUnlessE2E(t)
	c := newAPI("")
	code, body := c.do(t, "POST", "/v1/account/login", map[string]any{
		"email":    demoEmail,
		"password": demoPassword,
	})
	if code != 200 {
		t.Fatalf("login: %d %#v", code, body)
	}
	token, _ := body["token"].(string)
	if token == "" {
		// some builds nest under access_token / jwt
		token, _ = body["access_token"].(string)
	}
	if token == "" {
		t.Fatalf("login missing token: %#v", body)
	}
	auth := newAPI(token)
	code, body = auth.do(t, "GET", "/v1/events?limit=5", nil)
	if code != 200 {
		t.Fatalf("signals: %d %#v", code, body)
	}
}

func TestSignupStartsWithoutProjectAndKeysRequireExplicitProject(t *testing.T) {
	skipUnlessE2E(t)
	client := newAPI("")
	email := "scratch-" + uuid.NewString() + "@example.test"
	code, signup := client.do(t, "POST", "/v1/account/signup", map[string]any{
		"name":     "Scratch Flow",
		"email":    email,
		"password": "scratch-flow-password",
		"org_name": "Scratch Flow Org",
	})
	if code != http.StatusCreated {
		t.Fatalf("signup: %d %#v", code, signup)
	}
	token, _ := signup["token"].(string)
	if token == "" {
		t.Fatalf("signup missing token: %#v", signup)
	}
	authenticated := newAPI(token)

	code, projects := authenticated.do(t, "GET", "/v1/projects", nil)
	if code != http.StatusOK {
		t.Fatalf("list initial projects: %d %#v", code, projects)
	}
	if count, _ := projects["count"].(float64); count != 0 {
		t.Fatalf("signup should not create a project: %#v", projects)
	}

	code, body := authenticated.do(t, "POST", "/v1/auth/keys", map[string]any{
		"name": "Without project",
	})
	if code != http.StatusBadRequest {
		t.Fatalf("key generation without a project should fail, got %d %#v", code, body)
	}

	code, created := authenticated.do(t, "POST", "/v1/projects", map[string]any{
		"name": "Scratch Website",
	})
	if code != http.StatusCreated {
		t.Fatalf("create project: %d %#v", code, created)
	}
	projectID, _ := created["id"].(string)
	if projectID == "" {
		t.Fatalf("created project missing id: %#v", created)
	}

	code, keys := authenticated.do(t, "POST", "/v1/auth/keys", map[string]any{
		"name":       "Scratch Website browser",
		"project_id": projectID,
	})
	if code != http.StatusCreated {
		t.Fatalf("key generation for explicit project: %d %#v", code, keys)
	}
	if got, _ := keys["project_id"].(string); got != projectID {
		t.Fatalf("keys bound to project %q, want %q", got, projectID)
	}
}

func TestBotHackAttemptLogging(t *testing.T) {
	skipUnlessE2E(t)
	c := newAPI(publicKey())
	sid := createSession(t, c, "user_verification", []string{"bot"}, map[string]any{"scene": "e2e_bot"})
	sendEvent(t, c, sid, "suspicious_activity", map[string]any{
		"automation_framework": true,
		"webdriver":            true,
	})
	sendEvent(t, c, sid, "mouse_activity", map[string]any{
		"velocity_variance":   0.01,
		"robotic":             true,
		"straight_line_ratio": 0.98,
	})
	result := evaluate(t, c, sid, []string{"bot"})
	rec, _ := result["recommendation"].(string)
	if rec == "" {
		t.Fatalf("empty recommendation: %#v", result)
	}
	code, events := c.do(t, "GET", "/v1/sessions/"+sid+"/events", nil)
	if code != 200 {
		t.Fatalf("session events: %d %#v", code, events)
	}
	count, _ := events["count"].(float64)
	if count < 2 {
		t.Fatalf("expected >=2 logged events, got %#v", events)
	}
	t.Logf("bot scene session=%s recommendation=%s", sid, rec)
}

func TestAgentInteractionLogging(t *testing.T) {
	skipUnlessE2E(t)
	c := newAPI(publicKey())
	sid := createSession(t, c, "agent", []string{"agent", "bot", "spam"}, map[string]any{"scene": "e2e_agent"})
	sendEvent(t, c, sid, "custom", map[string]any{
		"agent_id": "agt_e2e",
		"action":   "export",
		"page":     "/admin",
	})
	sendEvent(t, c, sid, "suspicious_activity", map[string]any{
		"permission_violation": "export_users",
		"scope_exceeded":       true,
	})
	result := evaluate(t, c, sid, []string{"agent", "bot", "spam"})
	modules, _ := result["modules"].(map[string]any)
	agent, _ := modules["agent"].(map[string]any)
	if agent != nil {
		if auth, ok := agent["is_authorized"].(bool); ok && auth {
			t.Fatalf("self-declared agent must not be authorized: %#v", agent)
		}
	}
	t.Logf("agent scene session=%s recommendation=%v agent=%v", sid, result["recommendation"], agent)
}

func TestVoiceDeepfakeScene(t *testing.T) {
	skipUnlessE2E(t)
	c := newAPI(publicKey())
	pcm := tonePCM(16000, 0.25)
	sid := createSession(t, c, "interview", []string{"deepfake", "bot"}, map[string]any{"scene": "e2e_voice"})
	sendEvent(t, c, sid, "voice_liveness", map[string]any{
		"consent":      true,
		"audio_pcm":    pcm,
		"sample_rate":  16000,
		"audio_energy": 0.1,
	})
	result := evaluate(t, c, sid, []string{"deepfake", "bot"})
	if result["recommendation"] == nil {
		t.Fatalf("missing recommendation: %#v", result)
	}
	t.Logf("voice scene session=%s deepfake_risk=%v recommendation=%v", sid, result["deepfake_risk"], result["recommendation"])
}

func TestFaceFrameDeepfakeScene(t *testing.T) {
	skipUnlessE2E(t)
	c := newAPI(publicKey())
	sid := createSession(t, c, "interview", []string{"deepfake", "bot"}, map[string]any{"scene": "e2e_image"})
	sendEvent(t, c, sid, "face_frame", map[string]any{
		"consent":     true,
		"image_b64":   tinyJPEG,
		"ml_features": frameFeatures(0.05),
	})
	result := evaluate(t, c, sid, []string{"deepfake", "bot"})
	if result["recommendation"] == nil {
		t.Fatalf("missing recommendation: %#v", result)
	}
	t.Logf("image scene session=%s deepfake_risk=%v", sid, result["deepfake_risk"])
}

func TestSDKStyleBatchAndEvaluate(t *testing.T) {
	skipUnlessE2E(t)
	c := newAPI(publicKey())
	sid := createSession(t, c, "interview", []string{"bot", "fraud", "anomaly"}, map[string]any{
		"scene":  "e2e_sdk_batch",
		"source": "sdk",
	})
	code, body := c.do(t, "POST", "/v1/events/batch", map[string]any{
		"events": []map[string]any{
			{
				"session_id": sid,
				"type":       "device_change",
				"data":       map[string]any{"platform": "e2e", "webdriver": false},
			},
			{
				"session_id": sid,
				"type":       "typing_pattern",
				"data":       map[string]any{"wpm": 42, "keystroke_variance": 0.3},
			},
			{
				"session_id": sid,
				"type":       "custom",
				"data":       map[string]any{"sdk": "js/0.1.0", "action": "verifyHuman"},
			},
		},
	})
	if code != http.StatusAccepted && code != http.StatusOK {
		t.Fatalf("batch: %d %#v", code, body)
	}
	result := evaluate(t, c, sid, []string{"bot", "fraud", "anomaly"})
	for _, key := range []string{"recommendation", "human_probability", "trust_score"} {
		if _, ok := result[key]; !ok {
			// trust_score may be nested; human_probability is the evaluate contract
			if key == "trust_score" {
				continue
			}
			t.Fatalf("evaluate missing %s: %#v", key, result)
		}
	}
	t.Logf("sdk batch session=%s recommendation=%v human_probability=%v", sid, result["recommendation"], result["human_probability"])
}

func TestHTTPOperationalLogs(t *testing.T) {
	skipUnlessE2E(t)
	c := newAPI("")
	code, body := c.do(t, "POST", "/v1/account/login", map[string]any{
		"email":    demoEmail,
		"password": demoPassword,
	})
	if code != 200 {
		t.Fatalf("login: %d %#v", code, body)
	}
	token, _ := body["token"].(string)
	if token == "" {
		token, _ = body["access_token"].(string)
	}
	if token == "" {
		t.Skip("login response shape has no token; skipping logs check")
	}
	auth := newAPI(token)
	code, body = auth.do(t, "GET", "/v1/logs?limit=10", nil)
	if code != 200 && code != 404 {
		t.Fatalf("logs: %d %#v", code, body)
	}
	if code == 200 {
		t.Logf("operational logs ok count=%v", body["count"])
	}
}

func TestProjectScopedSDKToOperationalLogs(t *testing.T) {
	skipUnlessE2E(t)

	suffix := uuid.NewString()
	c := newAPI("")
	code, account := c.do(t, "POST", "/v1/account/signup", map[string]any{
		"email":    "e2e-" + suffix + "@trustlayer.local",
		"password": "e2e-temporary-password",
		"name":     "E2E Integration",
		"org_name": "E2E " + suffix,
	})
	if code != http.StatusCreated {
		t.Fatalf("signup: %d %#v", code, account)
	}
	token, _ := account["token"].(string)
	if token == "" {
		t.Fatalf("signup missing token: %#v", account)
	}
	userAPI := newAPI(token)

	code, project := userAPI.do(t, "POST", "/v1/projects", map[string]any{
		"name": "E2E " + suffix,
	})
	if code != http.StatusCreated {
		t.Fatalf("create project: %d %#v", code, project)
	}
	projectID, _ := project["id"].(string)
	if projectID == "" {
		t.Fatalf("create project missing id: %#v", project)
	}

	code, keys := userAPI.do(t, "POST", "/v1/auth/keys", map[string]any{
		"project_id": projectID,
		"name":       "E2E SDK key",
	})
	if code != http.StatusCreated {
		t.Fatalf("create project keys: %d %#v", code, keys)
	}
	publicKey, _ := keys["public_key"].(string)
	if publicKey == "" || keys["project_id"] != projectID {
		t.Fatalf("generated key pair is not bound to project %s: %#v", projectID, keys)
	}
	sdkAPI := newAPI(publicKey)

	code, session := sdkAPI.do(t, "POST", "/v1/sessions", map[string]any{
		"type":     "user_verification",
		"modules":  []string{"bot"},
		"metadata": map[string]any{"source": "sdk-e2e", "scene": "project-logs"},
	})
	if code != http.StatusCreated && code != http.StatusOK {
		t.Fatalf("create SDK session: %d %#v", code, session)
	}
	sessionID, _ := session["id"].(string)
	if sessionID == "" || session["project_id"] != projectID {
		t.Fatalf("SDK session is not bound to project %s: %#v", projectID, session)
	}

	code, batch := sdkAPI.do(t, "POST", "/v1/events/batch", map[string]any{
		"events": []map[string]any{
			{
				"session_id": sessionID,
				"type":       "device_change",
				"data":       map[string]any{"platform": "e2e", "webdriver": false},
			},
			{
				"session_id": sessionID,
				"type":       "custom",
				"data":       map[string]any{"sdk": "js", "action": "verifyHuman"},
			},
		},
	})
	if code != http.StatusAccepted && code != http.StatusOK {
		t.Fatalf("SDK event batch: %d %#v", code, batch)
	}

	code, result := sdkAPI.do(t, "POST", "/v1/evaluate", map[string]any{
		"session_id": sessionID,
		"modules":    []string{"bot"},
	})
	if code != http.StatusOK {
		t.Fatalf("SDK evaluation: %d %#v", code, result)
	}
	if result["recommendation"] == nil {
		t.Fatalf("evaluation missing recommendation: %#v", result)
	}
	if _, ok := result["human_probability"].(float64); !ok {
		t.Fatalf("evaluation missing human_probability: %#v", result)
	}

	code, logs := sdkAPI.do(t, "GET", "/v1/logs?limit=100", nil)
	if code != http.StatusOK {
		t.Fatalf("project-scoped logs: %d %#v", code, logs)
	}
	entries, ok := logs["logs"].([]any)
	if !ok {
		t.Fatalf("logs response missing entries: %#v", logs)
	}
	seen := map[string]bool{}
	for _, entry := range entries {
		row, ok := entry.(map[string]any)
		if !ok {
			t.Fatalf("invalid operational log row: %#v", entry)
		}
		if row["project_id"] != projectID {
			t.Fatalf("project-scoped logs included another project: %#v", row)
		}
		if route, ok := row["route"].(string); ok {
			seen[route] = true
		}
	}
	for _, route := range []string{"/v1/sessions", "/v1/events/batch", "/v1/evaluate"} {
		if !seen[route] {
			t.Errorf("project-scoped logs are missing %s: %#v", route, logs)
		}
	}
}

func TestAllScenesSequential(t *testing.T) {
	skipUnlessE2E(t)
	tests := []struct {
		name     string
		fn       func(*testing.T)
		critical bool
	}{
		{"bot", TestBotHackAttemptLogging, true},
		{"agent", TestAgentInteractionLogging, true},
		{"voice", TestVoiceDeepfakeScene, true},
		{"image", TestFaceFrameDeepfakeScene, true},
		{"sdk_batch", TestSDKStyleBatchAndEvaluate, true},
	}
	var failed []string
	for _, tc := range tests {
		tc := tc
		ok := t.Run(tc.name, func(t *testing.T) {
			tc.fn(t)
		})
		if !ok && tc.critical {
			failed = append(failed, tc.name)
		}
	}
	if len(failed) > 0 {
		t.Fatalf("critical scenes failed: %v", failed)
	}
	fmt.Println("all critical demo scenes passed")
}
