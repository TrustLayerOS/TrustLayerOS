package bot

import (
	"testing"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

func TestUnverifiedPasskeyEventDoesNotLowerBotScore(t *testing.T) {
	baseEvents := []*domain.Event{
		{Type: domain.EventTypeMouseActivity, Data: map[string]interface{}{"velocity_variance": 0.4}},
	}
	unbound := append(append([]*domain.Event(nil), baseEvents...), &domain.Event{
		Type: domain.EventTypePasskeyVerified,
		Data: map[string]interface{}{"challenge_bound": false},
	})
	ignored := Evaluate(nil, unbound)

	bound := append(append([]*domain.Event(nil), baseEvents...), &domain.Event{
		Type: domain.EventTypePasskeyVerified,
		Data: map[string]interface{}{"challenge_bound": true},
	})
	got := Evaluate(nil, bound)
	if got.BotProbability != ignored.BotProbability {
		t.Fatalf("unverified passkey changed bot probability: unbound %v bound %v", ignored.BotProbability, got.BotProbability)
	}
}
