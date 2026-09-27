package security

import "testing"

func TestReasonForDoesNotKeepSecrets(t *testing.T) {
	if got := ReasonFor(200, "ok"); got != "ok" {
		t.Fatalf("ok: %s", got)
	}
	if got := ReasonFor(401, ""); got != "unauthorized" {
		t.Fatalf("401: %s", got)
	}
	if got := ReasonFor(500, "Bearer super-secret"); got != "request_failed" {
		t.Fatalf("secret: %s", got)
	}
	if got := cleanRoute("/v1/evaluate?token=abc"); got != "/v1/evaluate" {
		t.Fatalf("route: %s", got)
	}
}
