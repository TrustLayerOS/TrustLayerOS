package mlclient

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCircuitBreakerOpensAfterFailures(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	c := New(srv.URL).WithCircuitBreaker(3, 200*time.Millisecond)
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		_ = c.post(ctx, "/ml/deepfake", map[string]any{}, &map[string]any{})
	}
	err := c.post(ctx, "/ml/deepfake", map[string]any{}, &map[string]any{})
	if err == nil || err.Error()[:12] != "ml circuit o" {
		t.Fatalf("expected circuit open, got %v", err)
	}
	if hits != 3 {
		t.Fatalf("expected 3 upstream hits before open, got %d", hits)
	}

	time.Sleep(220 * time.Millisecond)
	_ = c.post(ctx, "/ml/deepfake", map[string]any{}, &map[string]any{})
	if hits != 4 {
		t.Fatalf("expected half-open attempt after cooldown, hits=%d", hits)
	}
}
