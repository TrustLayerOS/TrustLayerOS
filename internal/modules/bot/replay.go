package bot

import (
	"hash/fnv"
	"strconv"
	"sync"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

// replayRing remembers coarse mouse signatures per org so a second session
// with the same deltas is scored as a replay. It is process-local.
type replayRing struct {
	mu   sync.Mutex
	seen map[string]map[uint64]struct{}
}

var trajectories = &replayRing{seen: map[string]map[uint64]struct{}{}}

// ResetReplay clears the in-process trajectory memory. Tests use it.
func ResetReplay() {
	trajectories.mu.Lock()
	trajectories.seen = map[string]map[uint64]struct{}{}
	trajectories.mu.Unlock()
}

// ReplayHit returns 1 when this org already saw the same capped mouse deltas.
func ReplayHit(session *domain.Session, events []*domain.Event) float64 {
	if session == nil || session.OrganizationID == "" {
		return 0
	}
	sig := mouseSignature(events)
	if sig == 0 {
		return 0
	}
	org := session.OrganizationID
	trajectories.mu.Lock()
	defer trajectories.mu.Unlock()
	bucket := trajectories.seen[org]
	if bucket == nil {
		bucket = map[uint64]struct{}{}
		trajectories.seen[org] = bucket
	}
	if _, ok := bucket[sig]; ok {
		return 1
	}
	if len(bucket) > 64 {
		for k := range bucket {
			delete(bucket, k)
			break
		}
	}
	bucket[sig] = struct{}{}
	return 0
}

func mouseSignature(events []*domain.Event) uint64 {
	var dx []float64
	for _, ev := range events {
		if ev == nil || ev.Type != domain.EventTypeMouseActivity || ev.Data == nil {
			continue
		}
		seq := floatList(ev.Data["mouse_dx"])
		if len(seq) > len(dx) {
			dx = seq
		}
	}
	if len(dx) < 4 {
		return 0
	}
	h := fnv.New64a()
	for _, v := range dx {
		_, _ = h.Write([]byte(strconv.FormatFloat(mathRound(v), 'f', 1, 64)))
		_, _ = h.Write([]byte{0})
	}
	return h.Sum64()
}

func floatList(v interface{}) []float64 {
	switch t := v.(type) {
	case []float64:
		return t
	case []interface{}:
		xs := make([]float64, 0, len(t))
		for _, item := range t {
			switch n := item.(type) {
			case float64:
				xs = append(xs, n)
			case int:
				xs = append(xs, float64(n))
			}
		}
		return xs
	default:
		return nil
	}
}

func mathRound(v float64) float64 {
	if v >= 0 {
		return float64(int(v*10+0.5)) / 10
	}
	return float64(int(v*10-0.5)) / 10
}
