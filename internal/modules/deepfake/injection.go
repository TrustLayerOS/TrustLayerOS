package deepfake

import (
	"strings"

	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/eventdata"
)

// injectionCues reads client frame hashes and screen-edge energy.
// A repeated hash is static_frames. Edge energy at or above 0.65 is screen_replay.
func injectionCues(events []*domain.Event) (static, screen bool) {
	counts := map[string]int{}
	var prev string
	for _, ev := range events {
		if ev == nil || ev.Data == nil || ev.Type != domain.EventTypeFaceFrame {
			continue
		}
		if rep, ok := ev.Data["repeated_frame"].(bool); ok && rep {
			static = true
		}
		if hash, ok := eventdata.String(ev.Data["frame_hash"]); ok && hash != "" {
			counts[hash]++
			if hash == prev || counts[hash] >= 2 {
				static = true
			}
			prev = hash
		}
		if edge, ok := eventdata.Float(ev.Data["screen_edge"]); ok && edge >= 0.65 {
			screen = true
		}
	}
	return
}

func virtualCamera(events []*domain.Event) bool {
	for _, ev := range events {
		if ev == nil || ev.Data == nil {
			continue
		}
		if on, ok := ev.Data["virtual_camera"].(bool); ok && on {
			return true
		}
		label, _ := eventdata.String(ev.Data["capture_label"])
		lower := strings.ToLower(label)
		if strings.Contains(lower, "virtual") || strings.Contains(lower, "obs") || strings.Contains(lower, "manycam") {
			return true
		}
	}
	return false
}
