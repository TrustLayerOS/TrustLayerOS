package modules

import (
	"context"
	"testing"
	"time"

	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/modules/interview"
	"github.com/trustlayer/trustlayeros/internal/modules/marketplace"
)

func TestResolveNamesAliases(t *testing.T) {
	got := ResolveNames([]string{"identity", "ai_detection", "behavior", "bot_detection", "deepfake", "marketplace"})
	want := map[string]bool{"interview": true, "bot": true, "deepfake": true, "marketplace": true}
	if len(got) != 4 {
		t.Fatalf("expected 4 canonical modules, got %v", got)
	}

	for _, n := range got {
		if !want[n] {
			t.Fatalf("unexpected module %s in %v", n, got)
		}
	}
}

func TestMarketplaceModuleUsesRoleSignalsAndReputation(t *testing.T) {
	session := &domain.Session{
		Type:     domain.SessionTypeTransaction,
		Metadata: map[string]interface{}{"marketplace_role": "seller"},
	}
	events := []*domain.Event{
		{Type: domain.EventTypeCustom, Data: map[string]interface{}{"fake_review": true}},
	}
	runner := NewRunner("")
	bundle := runner.RunWithReputation(context.Background(), session, events, []string{"marketplace"}, &domain.ReputationRecord{Score: 10})

	if !bundle.RanMarketplace || bundle.Marketplace == nil {
		t.Fatalf("expected marketplace result, got %+v", bundle)
	}
	if bundle.Marketplace.Role != string(marketplace.RoleSeller) {
		t.Fatalf("expected seller role, got %q", bundle.Marketplace.Role)
	}
	if bundle.Marketplace.Recommendation != "review" {
		t.Fatalf("expected low-reputation seller review, got %q", bundle.Marketplace.Recommendation)
	}
	if bundle.Marketplace.ReviewIntegrity >= 85 {
		t.Fatalf("fake-review signal should lower review integrity, got %.1f", bundle.Marketplace.ReviewIntegrity)
	}

	invalidRole := runner.Run(context.Background(), &domain.Session{
		Metadata: map[string]interface{}{"marketplace_role": "merchant"},
	}, events, []string{"marketplace"})
	if invalidRole.Marketplace == nil || invalidRole.Marketplace.Recommendation != "review" {
		t.Fatalf("invalid role must fail closed to review, got %+v", invalidRole.Marketplace)
	}
}

func TestEmptyEventsLowConfidenceNotFakeHuman(t *testing.T) {
	r := NewRunner("")
	sess := &domain.Session{ID: "sess_empty", Type: domain.SessionTypeInterview}
	b := r.Run(context.Background(), sess, nil, []string{"interview", "deepfake", "bot"})

	if b.HumanProbability >= 0.5 {
		t.Fatalf("empty events should not look like a verified human, got %v", b.HumanProbability)
	}
	if b.Confidence >= 0.4 {
		t.Fatalf("empty events should have low confidence, got %v", b.Confidence)
	}
	if !contains(b.Reasons, "insufficient_signals") {
		t.Fatalf("expected insufficient_signals, got %v", b.Reasons)
	}
	if b.Interview == nil || b.Deepfake == nil || b.Bot == nil {
		t.Fatalf("all phase-1 modules should run, got interview=%v deepfake=%v bot=%v", b.Interview, b.Deepfake, b.Bot)
	}
}

func TestInterviewWindowSwitchHeavyFlags(t *testing.T) {
	events := make([]*domain.Event, 0, 12)
	now := time.Now().UTC()
	for i := 0; i < 12; i++ {
		events = append(events, &domain.Event{
			Type:      domain.EventTypeWindowSwitch,
			Timestamp: now,
			Data:      map[string]interface{}{"count": float64(i + 1)},
		})
	}
	res := interview.Evaluate(&domain.Session{Type: domain.SessionTypeInterview}, events)
	if res.IntegrityScore >= 65 {
		t.Fatalf("heavy window switching should lower integrity, got %v", res.IntegrityScore)
	}
	if res.Recommendation != "flag" {
		t.Fatalf("expected flag, got %s (integrity=%.1f factors=%v)", res.Recommendation, res.IntegrityScore, res.RiskFactors)
	}

	r := NewRunner("")
	b := r.Run(context.Background(), &domain.Session{Type: domain.SessionTypeInterview}, events, []string{"interview"})
	if b.IntegrityScore >= 65 {
		t.Fatalf("runner integrity should drop, got %v", b.IntegrityScore)
	}
}

func TestLivenessPassedRaisesHumanProbability(t *testing.T) {
	events := []*domain.Event{
		{Type: domain.EventTypeLivenessPassed, Data: map[string]interface{}{
			"challenge": "look_left", "server_scored": true, "liveness_passed": true,
			"motion": map[string]interface{}{"left_right_delta": -0.02},
		}},
		{Type: domain.EventTypeLivenessPassed, Data: map[string]interface{}{
			"challenge": "blink", "server_scored": true, "liveness_passed": true,
			"motion": map[string]interface{}{"blink_delta": 0.02},
		}},
		{Type: domain.EventTypeFaceFrame, Data: map[string]interface{}{
			"server_scored": true, "deepfake_probability": 0.08, "ml_features": []interface{}{0.4, 0.4, 0.4},
		}},
		{Type: domain.EventTypeMouseActivity, Data: map[string]interface{}{"velocity_variance": 0.4}},
		{Type: domain.EventTypeTypingPattern, Data: map[string]interface{}{"cadence_variance": 0.3}},
	}
	r := NewRunner("")
	b := r.Run(context.Background(), &domain.Session{Type: domain.SessionTypeInterview}, events, []string{"interview", "deepfake", "bot"})
	if b.HumanProbability <= 0.45 {
		t.Fatalf("live verified session should raise human_probability, got %v reasons=%v", b.HumanProbability, b.Reasons)
	}
	if !contains(b.Reasons, "liveness_passed") {
		t.Fatalf("expected liveness_passed in reasons, got %v", b.Reasons)
	}
}

func TestClientLivenessIgnored(t *testing.T) {
	events := []*domain.Event{
		{Type: domain.EventTypeLivenessPassed, Data: map[string]interface{}{"challenge": "blink", "passed_client": true}},
		{Type: domain.EventTypeMouseActivity, Data: map[string]interface{}{"velocity_variance": 0.4}},
		{Type: domain.EventTypeTypingPattern, Data: map[string]interface{}{"cadence_variance": 0.3}},
	}
	r := NewRunner("")
	b := r.Run(context.Background(), &domain.Session{Type: domain.SessionTypeInterview}, events, []string{"interview", "deepfake", "bot"})
	if contains(b.Reasons, "liveness_passed") && !contains(b.Reasons, "client_liveness_ignored") {
		t.Fatalf("client-only liveness should not count as passed, got %v", b.Reasons)
	}
}

func TestSecondShieldsRunOnEvaluate(t *testing.T) {
	events := []*domain.Event{
		{Type: domain.EventTypeDeviceChange, Data: map[string]interface{}{"is_new": true}},
		{Type: domain.EventTypeDeviceChange, Data: map[string]interface{}{"is_new": true}},
		{Type: domain.EventTypeCustom, Data: map[string]interface{}{"message_content": "Click here for free money now"}},
		{Type: domain.EventTypeCustom, Data: map[string]interface{}{"agent_id": "agt_1", "owner_org": "org_x"}},
		{Type: domain.EventTypeSuspiciousActivity, Data: map[string]interface{}{"permission_violation": "exfil"}},
	}
	r := NewRunner("")
	b := r.Run(context.Background(), &domain.Session{Type: domain.SessionTypeTransaction}, events, []string{"fraud", "anomaly", "spam", "agent", "bot"})
	if b.Fraud == nil || b.Anomaly == nil || b.Spam == nil || b.Agent == nil || b.Bot == nil {
		t.Fatalf("expected second shields, fraud=%v anomaly=%v spam=%v agent=%v bot=%v", b.Fraud, b.Anomaly, b.Spam, b.Agent, b.Bot)
	}
	quiet := NewRunner("").Run(context.Background(), &domain.Session{Type: domain.SessionTypeTransaction}, []*domain.Event{
		{Type: domain.EventTypeCustom, Data: map[string]interface{}{"message_content": "hello"}},
	}, []string{"fraud"})
	if quiet.Fraud == nil || b.Fraud.FraudProbability <= quiet.Fraud.FraudProbability {
		t.Fatalf("device churn should raise fraud, got %v baseline %v", b.Fraud.FraudProbability, quiet.Fraud)
	}
	if !b.Spam.IsSpam && b.Spam.SpamProbability < 0.2 {
		t.Fatalf("spam keywords should move spam score, got %+v", b.Spam)
	}
}

func TestLivenessFailedCapsHumanProbability(t *testing.T) {
	events := []*domain.Event{
		{Type: domain.EventTypeLivenessFailed, Data: map[string]interface{}{"challenge": "look_left", "reason": "replay"}},
		{Type: domain.EventTypeMouseActivity, Data: map[string]interface{}{}},
		{Type: domain.EventTypeTypingPattern, Data: map[string]interface{}{}},
	}
	r := NewRunner("")
	b := r.Run(context.Background(), &domain.Session{Type: domain.SessionTypeInterview}, events, []string{"interview", "deepfake", "bot"})
	if b.HumanProbability > 0.35 {
		t.Fatalf("failed liveness should cap human_probability at 0.35, got %v", b.HumanProbability)
	}
}
