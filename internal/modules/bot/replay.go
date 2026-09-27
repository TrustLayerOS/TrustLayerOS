package bot

import (
	"context"
	"errors"
	"hash/fnv"
	"strconv"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/trustlayer/trustlayeros/internal/domain"
)

var errReplayUnavailable = errors.New("replay store unavailable")

const (
	// replayCap bounds how many distinct signatures one org keeps.
	replayCap = 64
	// defaultEventRetention matches retention_policies.event_retention_days.
	defaultEventRetention = 90 * 24 * time.Hour
	retentionCacheFor     = 10 * time.Minute
	// Hashes only. The pointer path itself is never written.
	replayKeyPrefix  = "bot:replay:"
	replayRingPrefix = "bot:replay:ring:"
)

// replayRing remembers coarse mouse signatures per org when Redis is unset
// or unreachable. Entries expire with the org's event retention.
type replayRing struct {
	mu   sync.Mutex
	seen map[string]map[uint64]time.Time
}

var trajectories = &replayRing{seen: map[string]map[uint64]time.Time{}}

// signatureStore is shared across API processes. hit stores the hash only.
type signatureStore interface {
	hit(ctx context.Context, orgID string, sig uint64, ttl time.Duration) (bool, error)
}

type redisStore struct {
	rdb *redis.Client
}

type ttlEntry struct {
	ttl time.Duration
	exp time.Time
}

var (
	sharedMu     sync.Mutex
	shared       signatureStore
	retentionFor func(context.Context, string) time.Duration
	ttlCache     = map[string]ttlEntry{}
)

// ConfigureSharedReplay remembers hashed mouse signatures in Redis so every
// API process for one org sees the same replay. ttlFor is how long a hash may
// be kept and must follow that org's event retention. A nil client leaves the
// in-process ring in place.
func ConfigureSharedReplay(rdb *redis.Client, ttlFor func(context.Context, string) time.Duration) {
	sharedMu.Lock()
	defer sharedMu.Unlock()
	if rdb == nil {
		shared = nil
	} else {
		shared = &redisStore{rdb: rdb}
	}
	retentionFor = ttlFor
	ttlCache = map[string]ttlEntry{}
}

// ResetReplay clears the in-process trajectory memory. Tests use it.
// Redis entries stay so another process still sees them.
func ResetReplay() {
	trajectories.mu.Lock()
	trajectories.seen = map[string]map[uint64]time.Time{}
	trajectories.mu.Unlock()
}

// ReplayHit returns 1 when this org already saw the same capped mouse deltas.
func ReplayHit(session *domain.Session, events []*domain.Event) float64 {
	return replayHit(context.Background(), session, events)
}

func replayHit(ctx context.Context, session *domain.Session, events []*domain.Event) float64 {
	if ctx == nil {
		ctx = context.Background()
	}
	if session == nil || session.OrganizationID == "" {
		return 0
	}
	sig := mouseSignature(events)
	if sig == 0 {
		return 0
	}
	org := session.OrganizationID
	ttl := lookupRetention(ctx, org)

	sharedMu.Lock()
	store := shared
	sharedMu.Unlock()
	if store != nil {
		hit, err := store.hit(ctx, org, sig, ttl)
		if err == nil {
			if hit {
				return 1
			}
			return 0
		}
	}
	if localRemember(org, sig, ttl) {
		return 1
	}
	return 0
}

func lookupRetention(ctx context.Context, orgID string) time.Duration {
	now := time.Now()
	sharedMu.Lock()
	if e, ok := ttlCache[orgID]; ok && now.Before(e.exp) {
		d := e.ttl
		sharedMu.Unlock()
		return d
	}
	fn := retentionFor
	sharedMu.Unlock()

	d := defaultEventRetention
	if fn != nil {
		if got := fn(ctx, orgID); got > 0 {
			d = got
		}
	}
	sharedMu.Lock()
	ttlCache[orgID] = ttlEntry{ttl: d, exp: now.Add(retentionCacheFor)}
	sharedMu.Unlock()
	return d
}

func localRemember(org string, sig uint64, ttl time.Duration) bool {
	if ttl <= 0 {
		ttl = defaultEventRetention
	}
	now := time.Now()
	trajectories.mu.Lock()
	defer trajectories.mu.Unlock()
	bucket := trajectories.seen[org]
	if bucket == nil {
		bucket = map[uint64]time.Time{}
		trajectories.seen[org] = bucket
	}
	for k, until := range bucket {
		if !until.After(now) {
			delete(bucket, k)
		}
	}
	if until, ok := bucket[sig]; ok && until.After(now) {
		return true
	}
	if len(bucket) > replayCap {
		for k := range bucket {
			delete(bucket, k)
			break
		}
	}
	bucket[sig] = now.Add(ttl)
	return false
}

func (s *redisStore) hit(ctx context.Context, orgID string, sig uint64, ttl time.Duration) (bool, error) {
	if s == nil || s.rdb == nil || orgID == "" || sig == 0 || ttl <= 0 {
		return false, errReplayUnavailable
	}
	sigHex := strconv.FormatUint(sig, 16)
	sigKey := replayKeyPrefix + orgID + ":" + sigHex
	added, err := s.rdb.SetNX(ctx, sigKey, "1", ttl).Result()
	if err != nil {
		return false, err
	}
	if !added {
		if left, ttlErr := s.rdb.TTL(ctx, sigKey).Result(); ttlErr == nil && (left < 0 || left > ttl) {
			_ = s.rdb.Expire(ctx, sigKey, ttl).Err()
		}
		return true, nil
	}
	s.rememberRing(ctx, orgID, sigHex, ttl)
	return false, nil
}

// rememberRing keeps at most replayCap hashes per org. The list holds hex
// signatures, not pointer paths, and its TTL is never extended past retention.
func (s *redisStore) rememberRing(ctx context.Context, orgID, sigHex string, ttl time.Duration) {
	ringKey := replayRingPrefix + orgID
	if err := s.rdb.RPush(ctx, ringKey, sigHex).Err(); err != nil {
		return
	}
	if d, err := s.rdb.TTL(ctx, ringKey).Result(); err == nil && (d < 0 || d > ttl) {
		_ = s.rdb.Expire(ctx, ringKey, ttl).Err()
	}
	n, err := s.rdb.LLen(ctx, ringKey).Result()
	if err != nil {
		return
	}
	for n > replayCap {
		old, popErr := s.rdb.LPop(ctx, ringKey).Result()
		if popErr != nil || old == "" {
			return
		}
		if old != sigHex {
			_ = s.rdb.Del(ctx, replayKeyPrefix+orgID+":"+old).Err()
		}
		n--
	}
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
