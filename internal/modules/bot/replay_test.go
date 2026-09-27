package bot

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/trustlayer/trustlayeros/internal/domain"
)

func TestSharedReplayAcrossProcesses(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	a := &redisStore{rdb: rdb}
	b := &redisStore{rdb: rdb}
	ctx := context.Background()
	ttl := 2 * time.Hour

	hit, err := a.hit(ctx, "org_a", 0xabc, ttl)
	if err != nil || hit {
		t.Fatalf("first sighting: hit=%v err=%v", hit, err)
	}
	hit, err = b.hit(ctx, "org_a", 0xabc, ttl)
	if err != nil || !hit {
		t.Fatalf("second process missed the signature: hit=%v err=%v", hit, err)
	}
	hit, err = b.hit(ctx, "org_b", 0xabc, ttl)
	if err != nil || hit {
		t.Fatalf("other org should not share memory: hit=%v err=%v", hit, err)
	}

	key := replayKeyPrefix + "org_a:" + strconv.FormatUint(0xabc, 16)
	left, err := rdb.TTL(ctx, key).Result()
	if err != nil || left <= 0 || left > ttl {
		t.Fatalf("ttl %v exceeds retention %v (err %v)", left, ttl, err)
	}
	stored, err := rdb.Get(ctx, key).Result()
	if err != nil || stored != "1" {
		t.Fatalf("stored %q, want the hash marker only", stored)
	}

	mr.FastForward(ttl + time.Second)
	hit, err = a.hit(ctx, "org_a", 0xabc, ttl)
	if err != nil || hit {
		t.Fatalf("signature lived past retention: hit=%v err=%v", hit, err)
	}
}

func TestSharedReplayClampsToShorterRetention(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	store := &redisStore{rdb: rdb}
	ctx := context.Background()
	if _, err := store.hit(ctx, "org_clamp", 42, 2*time.Hour); err != nil {
		t.Fatal(err)
	}
	hit, err := store.hit(ctx, "org_clamp", 42, 30*time.Minute)
	if err != nil || !hit {
		t.Fatalf("repeat hit=%v err=%v", hit, err)
	}
	key := replayKeyPrefix + "org_clamp:" + strconv.FormatUint(42, 16)
	left, err := rdb.TTL(ctx, key).Result()
	if err != nil || left <= 0 || left > 30*time.Minute {
		t.Fatalf("ttl %v longer than the shorter policy", left)
	}
}

func TestSharedReplayRingDropsOldestHash(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	store := &redisStore{rdb: rdb}
	ctx := context.Background()
	for i := uint64(1); i <= replayCap+1; i++ {
		hit, err := store.hit(ctx, "org_cap", i, time.Hour)
		if err != nil || hit {
			t.Fatalf("sig %d hit=%v err=%v", i, hit, err)
		}
	}
	if n, err := rdb.Exists(ctx, replayKeyPrefix+"org_cap:1").Result(); err != nil || n != 0 {
		t.Fatalf("oldest hash still stored: n=%d err=%v", n, err)
	}
	newest := replayKeyPrefix + "org_cap:" + strconv.FormatUint(replayCap+1, 16)
	if n, err := rdb.Exists(ctx, newest).Result(); err != nil || n != 1 {
		t.Fatalf("newest hash missing: n=%d err=%v", n, err)
	}
}

func TestEvaluateReplaySurvivesProcessReset(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() {
		ConfigureSharedReplay(nil, nil)
		ResetReplay()
		_ = rdb.Close()
	})
	ConfigureSharedReplay(rdb, func(context.Context, string) time.Duration {
		return 2 * time.Hour
	})
	ResetReplay()

	dx := []interface{}{12.5, -7.25, 3.5, 8.0, 1.5, -2.5, 4.0, 9.0}
	ev := []*domain.Event{{
		Type: domain.EventTypeMouseActivity,
		Data: map[string]interface{}{"mouse_dx": dx, "velocity_variance": 0.3},
	}}
	org := &domain.Session{OrganizationID: "org_eval_shared", Type: domain.SessionTypeUserVerification}
	Evaluate(org, ev)
	ResetReplay()
	second := Evaluate(org, ev)
	if !hasSignal(second.Signals, "replayed_trajectory") || second.BotProbability < 0.88 {
		t.Fatalf("replay should survive a process reset: %+v", second)
	}
	other := Evaluate(&domain.Session{OrganizationID: "org_eval_other", Type: domain.SessionTypeUserVerification}, ev)
	if hasSignal(other.Signals, "replayed_trajectory") {
		t.Fatalf("signature leaked across orgs: %v", other.Signals)
	}

	ctx := context.Background()
	keys, err := rdb.Keys(ctx, "bot:replay:*").Result()
	if err != nil || len(keys) == 0 {
		t.Fatalf("keys %v err %v", keys, err)
	}
	for _, k := range keys {
		if strings.Contains(k, "12.5") || strings.Contains(k, "mouse") {
			t.Fatalf("key contains a pointer path: %s", k)
		}
		switch typ, _ := rdb.Type(ctx, k).Result(); typ {
		case "string":
			v, _ := rdb.Get(ctx, k).Result()
			if v != "1" {
				t.Fatalf("signature value %q", v)
			}
			left, _ := rdb.TTL(ctx, k).Result()
			if left <= 0 || left > 2*time.Hour {
				t.Fatalf("key %s ttl %v", k, left)
			}
		case "list":
			members, _ := rdb.LRange(ctx, k, 0, -1).Result()
			for _, m := range members {
				if strings.ContainsAny(m, ".+-") {
					t.Fatalf("ring stored %q", m)
				}
			}
		default:
			t.Fatalf("unexpected redis type %s for %s", typ, k)
		}
	}
}

func TestReplayFallsBackWhenRedisDown(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() {
		ConfigureSharedReplay(nil, nil)
		ResetReplay()
		_ = rdb.Close()
	})
	ConfigureSharedReplay(rdb, func(context.Context, string) time.Duration {
		return time.Hour
	})
	mr.Close()
	ResetReplay()

	dx := []interface{}{2.0, -1.0, 3.0, 1.0, 2.0, -2.0, 1.0, 4.0}
	ev := []*domain.Event{{
		Type: domain.EventTypeMouseActivity,
		Data: map[string]interface{}{"mouse_dx": dx, "velocity_variance": 0.3},
	}}
	org := &domain.Session{OrganizationID: "org_fallback", Type: domain.SessionTypeUserVerification}
	first := Evaluate(org, ev)
	second := Evaluate(org, ev)
	if hasSignal(first.Signals, "replayed_trajectory") {
		t.Fatalf("first sighting flagged a replay: %v", first.Signals)
	}
	if !hasSignal(second.Signals, "replayed_trajectory") || second.BotProbability < 0.88 {
		t.Fatalf("local fallback missed the replay: %+v", second)
	}
}

func TestLocalReplayExpires(t *testing.T) {
	ConfigureSharedReplay(nil, nil)
	ResetReplay()
	t.Cleanup(ResetReplay)
	if localRemember("org_local", 9, time.Hour) {
		t.Fatal("first local sighting")
	}
	trajectories.mu.Lock()
	trajectories.seen["org_local"][9] = time.Now().Add(-time.Second)
	trajectories.mu.Unlock()
	if localRemember("org_local", 9, time.Hour) {
		t.Fatal("expired local signature should be recorded again")
	}
}

func hasSignal(signals []string, want string) bool {
	for _, s := range signals {
		if s == want {
			return true
		}
	}
	return false
}
