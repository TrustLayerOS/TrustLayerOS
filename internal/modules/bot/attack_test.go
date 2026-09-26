package bot

import (
	"testing"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

func mouseBusy() *domain.Event {
	return &domain.Event{
		Type: domain.EventTypeMouseActivity,
		Data: map[string]interface{}{
			"velocity_variance": 0.35,
			"robotic":           false,
			"mouse_movements":   40,
		},
	}
}

func TestAutomationFloorBeatsBusyMouse(t *testing.T) {
	human := Evaluate(nil, []*domain.Event{mouseBusy(), mouseBusy(), mouseBusy()})
	wired := Evaluate(nil, []*domain.Event{
		mouseBusy(), mouseBusy(), mouseBusy(),
		{Type: domain.EventTypeSuspiciousActivity, Data: map[string]interface{}{
			"webdriver": true, "automation_framework": true,
		}},
	})
	if wired.BotProbability < 0.92 || !wired.IsBot {
		t.Fatalf("automation bit should force a bot, got %+v", wired)
	}
	if wired.BotProbability <= human.BotProbability {
		t.Fatalf("busy mouse without webdriver should score lower: human %v wired %v", human.BotProbability, wired.BotProbability)
	}
}

func TestStraightLineBotIsNotHuman(t *testing.T) {
	dx := []interface{}{1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0}
	got := Evaluate(nil, []*domain.Event{{
		Type: domain.EventTypeMouseActivity,
		Data: map[string]interface{}{
			"straight_line_ratio": 0.98,
			"curvature":           0.02,
			"mouse_dx":            dx,
			"velocity_variance":   0.01,
		},
	}})
	if got.BotProbability < 0.85 || !got.IsBot {
		t.Fatalf("straight-line path scored as human: %+v", got)
	}
}

func TestHoneypotAndPasteAndTeleport(t *testing.T) {
	honey := Evaluate(nil, []*domain.Event{
		mouseBusy(),
		{Type: domain.EventTypeSuspiciousActivity, Data: map[string]interface{}{"honeypot": true}},
	})
	if honey.BotProbability < 0.9 {
		t.Fatalf("honeypot %v", honey.BotProbability)
	}
	paste := Evaluate(nil, []*domain.Event{{
		Type: domain.EventTypeTypingPattern,
		Data: map[string]interface{}{"paste_burst": true, "no_corrections": true, "key_delays": []interface{}{50.0, 50.0, 50.0, 50.0}},
	}})
	if paste.BotProbability < 0.8 {
		t.Fatalf("paste %v", paste.BotProbability)
	}
	tele := Evaluate(nil, []*domain.Event{{
		Type: domain.EventTypeMouseActivity,
		Data: map[string]interface{}{"teleport_gaps": 2, "velocity_variance": 0.4},
	}})
	if tele.BotProbability < 0.75 {
		t.Fatalf("teleport %v", tele.BotProbability)
	}
}

func TestLateWiggleAndScriptedLogin(t *testing.T) {
	dx := []interface{}{0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 4.0, 5.0, 4.0, 5.0, 4.0, 4.0, 5.0, 4.0}
	late := Evaluate(nil, []*domain.Event{{
		Type: domain.EventTypeMouseActivity,
		Data: map[string]interface{}{"mouse_dx": dx, "velocity_variance": 0.2},
	}})
	if late.BotProbability < 0.78 {
		t.Fatalf("late wiggle %v signals %v", late.BotProbability, late.Signals)
	}
	sess := &domain.Session{Type: domain.SessionTypeAuthentication}
	script := Evaluate(sess, []*domain.Event{
		{Type: domain.EventTypeDeviceChange, Data: map[string]interface{}{"is_new": true}},
		{Type: domain.EventTypeLoginAttempt, Data: map[string]interface{}{"failed": true}},
		{Type: domain.EventTypeLoginAttempt, Data: map[string]interface{}{"failed": true}},
		{Type: domain.EventTypeLoginAttempt, Data: map[string]interface{}{"failed": true}},
	})
	if script.BotProbability < 0.82 {
		t.Fatalf("scripted login %v signals %v", script.BotProbability, script.Signals)
	}
}

func TestInterviewWindowSwitchIsABotSignal(t *testing.T) {
	ev := []*domain.Event{mouseBusy()}
	for i := 0; i < 8; i++ {
		ev = append(ev, &domain.Event{Type: domain.EventTypeWindowSwitch, Data: map[string]interface{}{"index": i}})
	}
	got := Evaluate(&domain.Session{Type: domain.SessionTypeInterview}, ev)
	found := false
	for _, s := range got.Signals {
		if s == "window_switch_burst" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected window_switch_burst, got %v", got.Signals)
	}
}

func TestReplayTrajectoryAcrossSessions(t *testing.T) {
	ResetReplay()
	dx := []interface{}{2.0, -1.0, 3.0, 1.0, 2.0, -2.0, 1.0, 4.0}
	ev := []*domain.Event{{
		Type: domain.EventTypeMouseActivity,
		Data: map[string]interface{}{"mouse_dx": dx, "velocity_variance": 0.3},
	}}
	org := &domain.Session{OrganizationID: "org_test_replay", Type: domain.SessionTypeUserVerification}
	first := Evaluate(org, ev)
	second := Evaluate(org, ev)
	found := false
	for _, s := range second.Signals {
		if s == "replayed_trajectory" {
			found = true
		}
	}
	if !found || second.BotProbability < 0.88 {
		t.Fatalf("second identical path should replay: first %v second %+v", first.BotProbability, second)
	}
}

func TestFailedShapeRaisesBot(t *testing.T) {
	got := Evaluate(nil, []*domain.Event{{
		Type: domain.EventTypeBotChallengeFailed,
		Data: map[string]interface{}{"challenge_bound": true, "challenge_passed": false},
	}})
	if got.BotProbability < 0.9 {
		t.Fatalf("failed shape %v", got.BotProbability)
	}
}
