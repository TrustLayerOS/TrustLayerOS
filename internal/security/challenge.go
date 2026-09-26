// Package security — server-issued liveness challenges (nonce + TTL + one-time use).
package security

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"time"

	"github.com/redis/go-redis/v9"
)

const challengeTTL = 2 * time.Minute

var challengeActions = []string{"look_left", "look_right", "blink", "speak_digits"}

// LivenessChallenge is a one-time server-issued prompt bound to a session.
type LivenessChallenge struct {
	ChallengeID string    `json:"challenge_id"`
	SessionID   string    `json:"session_id"`
	Action      string    `json:"action"`
	Digits      string    `json:"digits,omitempty"`
	Nonce       string    `json:"nonce"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// ChallengeIssuer issues and consumes one-time liveness challenges.
type ChallengeIssuer struct {
	redis *redis.Client
}

func NewChallengeIssuer(rdb *redis.Client) *ChallengeIssuer {
	return &ChallengeIssuer{redis: rdb}
}

// Issue creates a fresh challenge for the session. count is how many actions to pick (1–3).
func (c *ChallengeIssuer) Issue(ctx context.Context, sessionID string, count int) ([]LivenessChallenge, error) {
	if c == nil || c.redis == nil {
		return nil, fmt.Errorf("challenge issuer unavailable")
	}
	if sessionID == "" {
		return nil, fmt.Errorf("session_id required")
	}
	if count < 1 {
		count = 1
	}
	if count > 3 {
		count = 3
	}

	actions := shuffledActions(count)
	out := make([]LivenessChallenge, 0, count)
	exp := time.Now().UTC().Add(challengeTTL)
	for i := 0; i < count; i++ {
		action := actions[i]
		ch := LivenessChallenge{
			ChallengeID: "lch_" + randomHex(16),
			SessionID:   sessionID,
			Action:      action,
			Nonce:       randomHex(16),
			ExpiresAt:   exp,
		}
		if action == "speak_digits" {
			ch.Digits = randomDigits(5)
		}
		raw, err := json.Marshal(ch)
		if err != nil {
			return nil, err
		}
		key := challengeKey(sessionID, ch.ChallengeID)
		if err := c.redis.Set(ctx, key, raw, challengeTTL).Err(); err != nil {
			return nil, fmt.Errorf("storing challenge: %w", err)
		}
		out = append(out, ch)
	}
	return out, nil
}

// Consume validates challenge_id belongs to session, is unexpired, and deletes it (one-time).
// Returns the stored challenge or an error.
func (c *ChallengeIssuer) Consume(ctx context.Context, sessionID, challengeID string) (*LivenessChallenge, error) {
	if c == nil || c.redis == nil {
		return nil, fmt.Errorf("challenge issuer unavailable")
	}
	if sessionID == "" || challengeID == "" {
		return nil, fmt.Errorf("challenge_id required")
	}
	key := challengeKey(sessionID, challengeID)
	raw, err := c.redis.GetDel(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, fmt.Errorf("challenge unknown or already used")
	}
	if err != nil {
		return nil, fmt.Errorf("challenge lookup failed: %w", err)
	}
	var ch LivenessChallenge
	if err := json.Unmarshal(raw, &ch); err != nil {
		return nil, fmt.Errorf("corrupt challenge")
	}
	if ch.SessionID != sessionID {
		return nil, fmt.Errorf("challenge session mismatch")
	}
	if time.Now().UTC().After(ch.ExpiresAt) {
		return nil, fmt.Errorf("challenge expired")
	}
	return &ch, nil
}

// IssuePasskey creates a one-time WebAuthn challenge bound to the session.
// The bytes are presence proof for this check, not an identity document.
func (c *ChallengeIssuer) IssuePasskey(ctx context.Context, sessionID string) (*LivenessChallenge, error) {
	if c == nil || c.redis == nil {
		return nil, fmt.Errorf("challenge issuer unavailable")
	}
	if sessionID == "" {
		return nil, fmt.Errorf("session_id required")
	}
	rawChallenge := make([]byte, 32)
	if _, err := rand.Read(rawChallenge); err != nil {
		return nil, err
	}
	exp := time.Now().UTC().Add(challengeTTL)
	ch := LivenessChallenge{
		ChallengeID: "pch_" + randomHex(16),
		SessionID:   sessionID,
		Action:      "passkey",
		Nonce:       hex.EncodeToString(rawChallenge),
		ExpiresAt:   exp,
	}
	raw, err := json.Marshal(ch)
	if err != nil {
		return nil, err
	}
	key := challengeKey(sessionID, ch.ChallengeID)
	if err := c.redis.Set(ctx, key, raw, challengeTTL).Err(); err != nil {
		return nil, fmt.Errorf("storing passkey challenge: %w", err)
	}
	return &ch, nil
}

// IssueBotShape issues a one-time click-the-shape prompt. The shape name is the
// expected click. A wrong selection fails when the event is ingested.
func (c *ChallengeIssuer) IssueBotShape(ctx context.Context, sessionID string) (*LivenessChallenge, error) {
	if c == nil || c.redis == nil {
		return nil, fmt.Errorf("challenge issuer unavailable")
	}
	if sessionID == "" {
		return nil, fmt.Errorf("session_id required")
	}
	shapes := []string{"circle", "square", "triangle"}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(len(shapes))))
	if err != nil {
		return nil, err
	}
	shape := shapes[int(n.Int64())]
	exp := time.Now().UTC().Add(challengeTTL)
	ch := LivenessChallenge{
		ChallengeID: "bch_" + randomHex(16),
		SessionID:   sessionID,
		Action:      "bot:" + shape,
		Nonce:       randomHex(16),
		ExpiresAt:   exp,
	}
	raw, err := json.Marshal(ch)
	if err != nil {
		return nil, err
	}
	key := challengeKey(sessionID, ch.ChallengeID)
	if err := c.redis.Set(ctx, key, raw, challengeTTL).Err(); err != nil {
		return nil, fmt.Errorf("storing bot challenge: %w", err)
	}
	return &ch, nil
}

// shuffledActions returns a random permutation so a replay cannot assume blink-then-left.
func shuffledActions(count int) []string {
	actions := append([]string{}, challengeActions...)
	for i := len(actions) - 1; i > 0; i-- {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			break
		}
		j := int(n.Int64())
		actions[i], actions[j] = actions[j], actions[i]
	}
	if count > len(actions) {
		count = len(actions)
	}
	return actions[:count]
}

func challengeKey(sessionID, challengeID string) string {
	return "liveness:ch:" + sessionID + ":" + challengeID
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func randomDigits(n int) string {
	out := make([]byte, n)
	for i := 0; i < n; i++ {
		v, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			out[i] = '0'
			continue
		}
		out[i] = byte('0' + v.Int64())
	}
	return string(out)
}
