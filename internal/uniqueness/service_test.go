package uniqueness

import (
	"testing"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

func TestExtractKeysHashesDevice(t *testing.T) {
	d, b := extractKeys([]*domain.Event{
		{Type: domain.EventTypeSessionStarted, Data: map[string]interface{}{"device_id": "abc-123"}},
	}, nil)
	if d == "" || d == "abc-123" {
		t.Fatalf("expected hashed device key, got %q", d)
	}
	if b != "" {
		t.Fatalf("expected empty behavior key, got %q", b)
	}
}

func TestExtractKeysBehaviorBurst(t *testing.T) {
	var events []*domain.Event
	for i := 0; i < 12; i++ {
		events = append(events, &domain.Event{Type: domain.EventTypeWindowSwitch, Data: map[string]interface{}{}})
	}
	_, b := extractKeys(events, nil)
	if b == "" {
		t.Fatal("expected behavior key for window-switch burst")
	}
}
