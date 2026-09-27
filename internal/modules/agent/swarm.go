package agent

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	// swarmWindow is the short span that can join sessions.
	swarmWindow = 3 * time.Minute
	// swarmMin is several sessions, above ordinary overlap of one or two.
	swarmMin = 4
	// defaultSwarmTTL matches event retention when no policy is configured.
	defaultSwarmTTL = 90 * 24 * time.Hour
	swarmKeyPrefix  = "agent:swarm:"
)

type swarmHit struct {
	session string
	at      time.Time
}

type localSwarm struct {
	mu   sync.Mutex
	seen map[string][]swarmHit
}

var (
	swarmMu     sync.Mutex
	swarmRedis  *redis.Client
	swarmTTLFor func(context.Context, string) time.Duration
	swarmLocal  = &localSwarm{seen: map[string][]swarmHit{}}
)

// ConfigureSharedSwarm keeps a hash of a flow, not a pointer path, so every
// API process for one org can see the same short window. ttlFor is the org
// event retention. A nil client uses process memory.
func ConfigureSharedSwarm(rdb *redis.Client, ttlFor func(context.Context, string) time.Duration) {
	swarmMu.Lock()
	defer swarmMu.Unlock()
	swarmRedis = rdb
	swarmTTLFor = ttlFor
}

// ResetSwarm clears process memory. Tests use it. Redis entries stay.
func ResetSwarm() {
	swarmLocal.mu.Lock()
	swarmLocal.seen = map[string][]swarmHit{}
	swarmLocal.mu.Unlock()
}

func flowHash(page, action string) string {
	sum := sha256.Sum256([]byte(page + "\n" + action))
	return hex.EncodeToString(sum[:])
}

func observeSwarm(ctx context.Context, orgID, sessionID, flow string) bool {
	if orgID == "" || sessionID == "" || flow == "" {
		return false
	}
	ttl := swarmRetention(ctx, orgID)
	swarmMu.Lock()
	rdb := swarmRedis
	swarmMu.Unlock()
	if rdb != nil {
		hit, err := redisObserve(ctx, rdb, orgID, sessionID, flow, ttl)
		if err == nil {
			return hit
		}
	}
	return localObserve(orgID, sessionID, flow)
}

func swarmRetention(ctx context.Context, orgID string) time.Duration {
	swarmMu.Lock()
	fn := swarmTTLFor
	swarmMu.Unlock()
	if fn == nil {
		return defaultSwarmTTL
	}
	ttl := fn(ctx, orgID)
	if ttl <= 0 {
		return defaultSwarmTTL
	}
	return ttl
}

func redisObserve(ctx context.Context, rdb *redis.Client, orgID, sessionID, flow string, ttl time.Duration) (bool, error) {
	key := swarmKeyPrefix + orgID + ":" + flow
	now := time.Now().UTC()
	cutoff := now.Add(-swarmWindow).UnixMilli()
	pipe := rdb.TxPipeline()
	pipe.ZRemRangeByScore(ctx, key, "-inf", strconv.FormatInt(cutoff, 10))
	pipe.ZAdd(ctx, key, redis.Z{Score: float64(now.UnixMilli()), Member: sessionID})
	card := pipe.ZCard(ctx, key)
	pipe.Expire(ctx, key, ttl)
	if _, err := pipe.Exec(ctx); err != nil {
		return false, err
	}
	return card.Val() >= swarmMin, nil
}

func localObserve(orgID, sessionID, flow string) bool {
	key := orgID + ":" + flow
	now := time.Now().UTC()
	cutoff := now.Add(-swarmWindow)
	swarmLocal.mu.Lock()
	defer swarmLocal.mu.Unlock()
	prev := swarmLocal.seen[key]
	kept := make([]swarmHit, 0, len(prev)+1)
	seen := map[string]bool{}
	for _, hit := range prev {
		if hit.at.Before(cutoff) {
			continue
		}
		kept = append(kept, hit)
		seen[hit.session] = true
	}
	if !seen[sessionID] {
		kept = append(kept, swarmHit{session: sessionID, at: now})
	}
	swarmLocal.seen[key] = kept
	return len(kept) >= swarmMin
}
