package bot

import (
	"testing"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

func TestPasskeyLowersBotScoreOnlyWhenChallengeBound(t *testing.T) {
	baseEvents := []*domain.Event{
		{Type: domain.EventTypeMouseActivity, Data: map[string]interface{}{"velocity_variance": 0.4}},
	}
	unbound := append(baseEvents, &domain.Event{
		Type: domain.EventTypePasskeyVerified,
		Data: map[string]interface{}{"challenge_bound": false},
	})
	ignored := Evaluate(nil, unbound)

	bound := append(baseEvents, &domain.Event{
		Type: domain.EventTypePasskeyVerified,
		Data: map[string]interface{}{"challenge_bound": true},
	})
	got := Evaluate(nil, bound)
	if got.BotProbability >= ignored.BotProbability {
		t.Fatalf("bound passkey should lower bot probability: unbound %v bound %v", ignored.BotProbability, got.BotProbability)
	}
	found := false
	for _, s := range got.Signals {
		if s == "passkey_present" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected passkey_present, got %v", got.Signals)
	}
}
