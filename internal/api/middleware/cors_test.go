package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCORSAllowlist(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CORS([]string{"http://localhost:3000", "https://app.example.com"}))
	r.GET("/v1/ping", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	req := httptest.NewRequest(http.MethodGet, "/v1/ping", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Fatalf("allowed origin missing, got %q", got)
	}

	req2 := httptest.NewRequest(http.MethodGet, "/v1/ping", nil)
	req2.Header.Set("Origin", "https://evil.example")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if got := w2.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("evil origin should be blank, got %q", got)
	}

	req3 := httptest.NewRequest(http.MethodOptions, "/v1/integration", nil)
	req3.Header.Set("Origin", "http://localhost:3000")
	req3.Header.Set("Access-Control-Request-Headers", "authorization,content-type,x-trustlayer-sdk")
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if got := w3.Header().Get("Access-Control-Allow-Headers"); got == "" {
		t.Fatal("CORS preflight did not advertise allowed headers")
	}
	for _, header := range []string{"X-TrustLayer-SDK", "X-TrustLayer-Nonce", "X-TrustLayer-Biometric"} {
		if !strings.Contains(strings.ToLower(w3.Header().Get("Access-Control-Allow-Headers")), strings.ToLower(header)) {
			t.Errorf("CORS preflight is missing SDK header %q", header)
		}
	}
}
