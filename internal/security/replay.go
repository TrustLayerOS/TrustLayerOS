package security

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const nonceTTL = 5 * time.Minute

// ReplayProtector prevents processing of duplicate/replayed requests
// by tracking nonces in Redis with a short TTL.
type ReplayProtector struct {
	redis *redis.Client
}

func NewReplayProtector(rdb *redis.Client) *ReplayProtector {
	return &ReplayProtector{redis: rdb}
}

// CheckAndStore returns an error if the nonce was already seen within the TTL window.
// On first use it stores the nonce and returns nil.
// Redis failures fail closed — authenticity paths must not proceed without replay protection.
func (r *ReplayProtector) CheckAndStore(ctx context.Context, nonce string) error {
	if nonce == "" {
		return fmt.Errorf("nonce is required")
	}
	if r == nil || r.redis == nil {
		return fmt.Errorf("replay protector unavailable")
	}

	key := "nonce:" + nonce

	set, err := r.redis.SetNX(ctx, key, "1", nonceTTL).Result()
	if err != nil {
		return fmt.Errorf("replay store unavailable: %w", err)
	}
	if !set {
		return fmt.Errorf("replay detected: nonce already used")
	}
	return nil
}

// ValidateTimestamp checks that a request timestamp is within an acceptable
// window to prevent timestamp manipulation attacks.
func ValidateTimestamp(ts time.Time, tolerance time.Duration) error {
	if ts.IsZero() {
		return fmt.Errorf("timestamp is required")
	}
	if tolerance == 0 {
		tolerance = 5 * time.Minute
	}

	diff := time.Since(ts)
	if diff < -tolerance || diff > tolerance {
		return fmt.Errorf("timestamp %v is outside acceptable window ±%v", ts, tolerance)
	}
	return nil
}
