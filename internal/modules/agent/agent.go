package agent

import (
	"math"
	"time"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

// AgentVerificationResult is the trust output for an AI agent session.
type AgentVerificationResult struct {
	TrustScore          float64  `json:"trust_score"`
	IsAuthorized        bool     `json:"is_authorized"`
	OwnerVerified       bool     `json:"owner_verified"`
	BehaviorRisk        float64  `json:"behavior_risk"`
	PermissionViolations []string `json:"permission_violations"`
	Recommendation      string   `json:"recommendation"` // allow | monitor | restrict | block
	Signals             []string `json:"signals"`
}

// Evaluate assesses an AI agent's trustworthiness and authorization status.
// Agents are treated as non-human actors and held to stricter behavioral standards.
func Evaluate(session *domain.Session, events []*domain.Event, reputation *domain.ReputationRecord) AgentVerificationResult {
	trustScore := 60.0 // agents start at neutral — they must earn trust
	behaviorRisk := 15.0
	ownerVerified := false
	var permViolations []string
	var signals []string

	actionsPerformed := 0
	unusualActions := 0
	lastEventTime := time.Time{}

	for _, ev := range events {
		// Track action velocity
		if !lastEventTime.IsZero() {
			gap := ev.Timestamp.Sub(lastEventTime)
			// Agent acting faster than 10 actions/second is suspicious
			if gap < 100*time.Millisecond && actionsPerformed > 0 {
				behaviorRisk = math.Min(100, behaviorRisk+5)
				signals = append(signals, "high_velocity_actions")
			}
		}
		lastEventTime = ev.Timestamp
		actionsPerformed++

		switch ev.Type {

		case domain.EventTypeIdentityVerified:
			ownerVerified = true
			trustScore = math.Min(100, trustScore+20)
			signals = append(signals, "owner_identity_verified")

		case domain.EventTypeSuspiciousActivity:
			unusualActions++
			behaviorRisk = math.Min(100, behaviorRisk+15)

			// Check for specific agent violations
			if violation, ok := ev.Data["permission_violation"].(string); ok {
				permViolations = append(permViolations, violation)
				trustScore = math.Max(0, trustScore-20)
				signals = append(signals, "permission_violation: "+violation)
			}

			if _, ok := ev.Data["scope_exceeded"].(bool); ok {
				permViolations = append(permViolations, "scope_exceeded")
				trustScore = math.Max(0, trustScore-15)
				behaviorRisk = math.Min(100, behaviorRisk+20)
			}

		case domain.EventTypeCustom:
			actionType, _ := ev.Data["action_type"].(string)

			// Agent declared its identity/owner
			if ev.Data["agent_id"] != nil && ev.Data["owner_org"] != nil {
				trustScore = math.Min(100, trustScore+10)
				signals = append(signals, "agent_identity_declared")
			}

			// Agent requested unexpected permissions
			if _, ok := ev.Data["unexpected_permission_request"].(bool); ok {
				permViolations = append(permViolations, "unexpected_permission: "+actionType)
				behaviorRisk = math.Min(100, behaviorRisk+20)
				trustScore = math.Max(0, trustScore-10)
			}

			// Data exfiltration pattern
			if bytes, ok := ev.Data["data_size_bytes"].(float64); ok && bytes > 10_000_000 {
				behaviorRisk = math.Min(100, behaviorRisk+30)
				signals = append(signals, "large_data_transfer")
				permViolations = append(permViolations, "potential_data_exfiltration")
			}
		}
	}

	// Apply reputation
	if reputation != nil {
		repBonus := (reputation.Score - 50) * 0.25
		trustScore = math.Max(0, math.Min(100, trustScore+repBonus))
	}

	// Penalize for unusual action density
	if actionsPerformed > 0 {
		unusualRatio := float64(unusualActions) / float64(actionsPerformed)
		if unusualRatio > 0.3 {
			behaviorRisk = math.Min(100, behaviorRisk+unusualRatio*30)
			signals = append(signals, "high_unusual_action_ratio")
		}
	}

	isAuthorized := ownerVerified && trustScore >= 50 && len(permViolations) == 0
	recommendation := classifyAgentRecommendation(trustScore, behaviorRisk, len(permViolations))

	return AgentVerificationResult{
		TrustScore:           math.Round(trustScore*10) / 10,
		IsAuthorized:         isAuthorized,
		OwnerVerified:        ownerVerified,
		BehaviorRisk:         math.Round(behaviorRisk*10) / 10,
		PermissionViolations: permViolations,
		Recommendation:       recommendation,
		Signals:              signals,
	}
}

func classifyAgentRecommendation(trust, behaviorRisk float64, violations int) string {
	switch {
	case violations >= 3 || trust < 20 || behaviorRisk >= 85:
		return "block"
	case violations >= 1 || trust < 40 || behaviorRisk >= 60:
		return "restrict"
	case trust < 65 || behaviorRisk >= 40:
		return "monitor"
	default:
		return "allow"
	}
}
