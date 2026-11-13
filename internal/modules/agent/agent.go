package agent

import (
	"context"
	"math"
	"time"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

// Evaluate assesses an AI agent's trustworthiness and authorization status.
// Heuristic research scorer — agents start neutral and must earn trust.
// Self-declared identity_verified / agent_id events are NOT sufficient for authorization.
func Evaluate(session *domain.Session, events []*domain.Event, reputation *domain.ReputationRecord) domain.AgentResult {
	return EvaluateContext(context.Background(), session, events, reputation)
}

// EvaluateContext is Evaluate with a context so swarm memory can use Redis.
func EvaluateContext(ctx context.Context, session *domain.Session, events []*domain.Event, reputation *domain.ReputationRecord) domain.AgentResult {
	if ctx == nil {
		ctx = context.Background()
	}
	trustScore := 50.0
	behaviorRisk := 25.0
	ownerVerified := false
	var permViolations []string
	var signals []string

	actionsPerformed := 0
	unusualActions := 0
	lastEventTime := time.Time{}

	for _, ev := range events {
		if !lastEventTime.IsZero() {
			gap := ev.Timestamp.Sub(lastEventTime)
			if gap < 100*time.Millisecond && actionsPerformed > 0 {
				behaviorRisk = math.Min(100, behaviorRisk+5)
				signals = append(signals, "high_velocity_actions")
			}
		}
		lastEventTime = ev.Timestamp
		actionsPerformed++

		switch ev.Type {

		case domain.EventTypeIdentityVerified:
			// Client-emitted identity_verified is advisory only — never authorizes.
			signals = append(signals, "identity_declared_unverified")
			trustScore = math.Min(100, trustScore+2)

		case domain.EventTypeSuspiciousActivity:
			unusualActions++
			behaviorRisk = math.Min(100, behaviorRisk+15)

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

			// Self-declared agent_id / owner_org is not cryptographic proof.
			if ev.Data["agent_id"] != nil {
				signals = append(signals, "agent_identity_declared_unverified")
				if sig, ok := ev.Data["agent_signature"].(string); ok && sig != "" {
					// Presence of a signature field is noted; verification is out of band.
					signals = append(signals, "agent_signature_present")
					trustScore = math.Min(100, trustScore+5)
				}
			}

			if _, ok := ev.Data["unexpected_permission_request"].(bool); ok {
				permViolations = append(permViolations, "unexpected_permission: "+actionType)
				behaviorRisk = math.Min(100, behaviorRisk+20)
				trustScore = math.Max(0, trustScore-10)
			}

			if bytes, ok := ev.Data["data_size_bytes"].(float64); ok && bytes > 10_000_000 {
				behaviorRisk = math.Min(100, behaviorRisk+30)
				signals = append(signals, "large_data_transfer")
				permViolations = append(permViolations, "potential_data_exfiltration")
			}
		}
	}

	if reputation != nil {
		repBonus := (reputation.Score - 50) * 0.25
		trustScore = math.Max(0, math.Min(100, trustScore+repBonus))
		if reputation.Score >= 80 {
			ownerVerified = true
			signals = append(signals, "owner_reputation_verified")
		}
	}

	if actionsPerformed > 0 {
		unusualRatio := float64(unusualActions) / float64(actionsPerformed)
		if unusualRatio > 0.3 {
			behaviorRisk = math.Min(100, behaviorRisk+unusualRatio*30)
			signals = append(signals, "high_unusual_action_ratio")
		}
	}

	// A self-declared agent id is not proof. The server decides from the page
	// and the action the client recorded, plus whether a person actually moved.
	if agentLike, flow := pageUse(events); agentLike {
		signals = append(signals, "agent_page_action")
		behaviorRisk = math.Min(100, behaviorRisk+55)
		orgID, sessionID := "", ""
		if session != nil {
			orgID, sessionID = session.OrganizationID, session.ID
		}
		if observeSwarm(ctx, orgID, sessionID, flow) {
			signals = append([]string{"agent_swarm"}, signals...)
			behaviorRisk = 100
		}
	}

	// Authorization requires reputation-backed owner proof — not event self-declaration.
	isAuthorized := ownerVerified && trustScore >= 50 && len(permViolations) == 0
	recommendation := classifyAgentRecommendation(trustScore, behaviorRisk, len(permViolations))

	return domain.AgentResult{
		Implementation:       "heuristic",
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
