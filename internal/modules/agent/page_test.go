package agent

import (
	"testing"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

func TestDeclaredAgentIDDoesNotRestrict(t *testing.T) {
	ResetSwarm()
	res := Evaluate(&domain.Session{ID: "s1", OrganizationID: "org"}, []*domain.Event{
		{Type: domain.EventTypeCustom, Data: map[string]interface{}{"agent_id": "agt_1", "owner_org": "org"}},
	}, nil)
	if res.Recommendation == "restrict" || res.Recommendation == "block" {
		t.Fatalf("declared id must not restrict, got %s signals %v", res.Recommendation, res.Signals)
	}
	for _, s := range res.Signals {
		if s == "agent_page_action" || s == "agent_swarm" {
			t.Fatalf("unexpected %s", s)
		}
	}
}

func TestAgentPageActionWithoutHumanMovementRestricts(t *testing.T) {
	ResetSwarm()
	res := Evaluate(&domain.Session{ID: "s1", OrganizationID: "org"}, []*domain.Event{
		{Type: domain.EventTypeCustom, Data: map[string]interface{}{"page": "/checkout", "action": "payment"}},
	}, nil)
	if res.Recommendation != "restrict" && res.Recommendation != "block" {
		t.Fatalf("got %s signals %v", res.Recommendation, res.Signals)
	}
	if !has(res.Signals, "agent_page_action") {
		t.Fatalf("missing signal: %v", res.Signals)
	}
}

func TestPersonCompletingTheSamePageIsNotBlocked(t *testing.T) {
	ResetSwarm()
	res := Evaluate(&domain.Session{ID: "s1", OrganizationID: "org"}, []*domain.Event{
		{Type: domain.EventTypeMouseActivity, Data: map[string]interface{}{"velocity_variance": 0.4}},
		{Type: domain.EventTypeTypingPattern, Data: map[string]interface{}{"cadence_variance": 0.2}},
		{Type: domain.EventTypeCustom, Data: map[string]interface{}{"page": "/checkout", "action": "payment"}},
	}, nil)
	if res.Recommendation == "restrict" || res.Recommendation == "block" {
		t.Fatalf("person blocked: %s %v", res.Recommendation, res.Signals)
	}
	if has(res.Signals, "agent_page_action") {
		t.Fatal("human page use flagged as agent")
	}
}

func TestUnverifiedPasskeyIsNotHumanMovement(t *testing.T) {
	events := []*domain.Event{
		{Type: domain.EventTypeCustom, Data: map[string]interface{}{"page": "/checkout", "action": "payment"}},
		{Type: domain.EventTypePasskeyVerified, Data: map[string]interface{}{"challenge_bound": true}},
	}
	if humanMoved(events) {
		t.Fatal("unverified passkey event must not count as human movement")
	}
}

func TestSwarmJoinsAgentSessionsOnTheSameFlow(t *testing.T) {
	ResetSwarm()
	var last domain.AgentResult
	for i := 1; i <= 4; i++ {
		last = Evaluate(&domain.Session{ID: "s" + string(rune('0'+i)), OrganizationID: "org-swarm"}, []*domain.Event{
			{Type: domain.EventTypeCustom, Data: map[string]interface{}{"page": "/login", "action": "login"}},
		}, nil)
	}
	if !has(last.Signals, "agent_swarm") {
		t.Fatalf("fourth session missing swarm: %v", last.Signals)
	}
	if last.Recommendation != "block" {
		t.Fatalf("swarm recommendation %s", last.Recommendation)
	}
}

func TestBusyHumanTrafficDoesNotRaiseSwarm(t *testing.T) {
	ResetSwarm()
	for i := 0; i < 8; i++ {
		res := Evaluate(&domain.Session{ID: "h" + string(rune('a'+i)), OrganizationID: "org-busy"}, []*domain.Event{
			{Type: domain.EventTypeMouseActivity, Data: map[string]interface{}{"velocity_variance": 0.4}},
			{Type: domain.EventTypeCustom, Data: map[string]interface{}{"page": "/login", "action": "login"}},
		}, nil)
		if has(res.Signals, "agent_swarm") {
			t.Fatal("human traffic raised a swarm")
		}
	}
}

func has(xs []string, want string) bool {
	for _, x := range xs {
		if x == want {
			return true
		}
	}
	return false
}
