package agent

import (
	"strings"
	"unicode"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

// pageUse reports an agent using a page's real controls.
// A self-declared id is ignored. A person who actually moved is not flagged.
func pageUse(events []*domain.Event) (agentLike bool, flow string) {
	page, action, ok := latestPageAction(events)
	if !ok {
		return false, ""
	}
	if humanMoved(events) {
		return false, ""
	}
	return true, flowHash(page, action)
}

func latestPageAction(events []*domain.Event) (page, action string, ok bool) {
	for _, ev := range events {
		if ev == nil || ev.Type != domain.EventTypeCustom || ev.Data == nil {
			continue
		}
		p := cleanPage(stringField(ev.Data["page"]))
		a := cleanAction(stringField(ev.Data["action"]))
		if p == "" || a == "" {
			continue
		}
		page, action, ok = p, a, true
	}
	return page, action, ok
}

func humanMoved(events []*domain.Event) bool {
	for _, ev := range events {
		if ev == nil || ev.Data == nil {
			continue
		}
		switch ev.Type {
		case domain.EventTypeMouseActivity:
			if velocity, ok := ev.Data["velocity_variance"].(float64); ok && velocity >= 0.15 {
				return true
			}
		case domain.EventTypeTypingPattern:
			if variance, ok := ev.Data["cadence_variance"].(float64); ok && variance >= 0.08 {
				return true
			}
		case domain.EventTypePasskeyVerified:
			return true
		}
	}
	return false
}

func stringField(v interface{}) string {
	s, _ := v.(string)
	return s
}

func cleanPage(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "?#"); i >= 0 {
		s = s[:i]
	}
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
	if s == "" || len(s) > 180 {
		return ""
	}
	return s
}

func cleanAction(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" || len(s) > 48 {
		return ""
	}
	for _, r := range s {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '_' && r != '-' {
			return ""
		}
	}
	return s
}
