package policy

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/trustlayer/trustlayeros/internal/calibration"
	"github.com/trustlayer/trustlayeros/internal/domain"
)

// Engine evaluates policies against trust and risk scores.
type Engine struct {
	db *pgxpool.Pool
}

func NewEngine(db *pgxpool.Pool) *Engine {
	return &Engine{db: db}
}

// Evaluate runs all policies for an org and returns the highest-priority decision.
func (e *Engine) Evaluate(ctx context.Context, orgID string, trust domain.TrustScore, risk domain.RiskScore, signals ...domain.PolicySignals) (domain.PolicyDecision, error) {
	var sig domain.PolicySignals
	if len(signals) > 0 {
		sig = signals[0]
	}

	policies, err := e.loadPolicies(ctx, orgID)
	if err != nil {
		return e.defaultDecision(trust, risk, sig), nil
	}

	policies = append(policies, defaultPolicies()...)

	for _, pol := range policies {
		if !pol.Enabled {
			continue
		}
		if e.matches(pol, trust, risk, sig) {
			return domain.PolicyDecision{
				Triggered:  true,
				Action:     pol.Action,
				PolicyID:   pol.ID,
				PolicyName: pol.Name,
				Reasons:    e.buildReasons(pol, trust, risk),
			}, nil
		}
	}

	return domain.PolicyDecision{
		Triggered:  false,
		Action:     domain.PolicyActionAllow,
		PolicyName: "default_allow",
		Reasons:    []string{"No policy triggered; interaction is within safe thresholds"},
	}, nil
}

func (e *Engine) matches(pol domain.Policy, trust domain.TrustScore, risk domain.RiskScore, sig domain.PolicySignals) bool {
	results := make([]bool, 0, len(pol.Conditions))

	for _, cond := range pol.Conditions {
		val := e.resolveField(cond.Field, trust, risk, sig)
		results = append(results, e.evalCondition(val, cond.Operator, cond.Value))
	}

	if len(results) == 0 {
		return false
	}

	logic := pol.ConditionLogic
	if logic == "" {
		logic = "AND"
	}

	if logic == "OR" {
		for _, r := range results {
			if r {
				return true
			}
		}
		return false
	}

	// AND (default)
	for _, r := range results {
		if !r {
			return false
		}
	}
	return true
}

func (e *Engine) resolveField(field string, trust domain.TrustScore, risk domain.RiskScore, sig domain.PolicySignals) float64 {
	switch field {
	case "trust_score":
		return trust.Score
	case "risk_score":
		return risk.Score
	case "identity_risk":
		return risk.Dimensions.IdentityRisk
	case "device_risk":
		return risk.Dimensions.DeviceRisk
	case "behavior_risk":
		return risk.Dimensions.BehaviorRisk
	case "content_risk":
		return risk.Dimensions.ContentRisk
	case "deepfake_risk", "deepfake_probability":
		if !sig.HasDeepfake {
			// Missing deepfake module → treat as elevated risk (fail closed).
			return 0.7
		}
		return sig.DeepfakeRisk
	case "voice_clone_risk":
		if !sig.HasDeepfake {
			return 0
		}
		return sig.VoiceCloneRisk
	case "integrity_score":
		if !sig.HasIntegrity {
			return 40
		}
		return sig.IntegrityScore
	case "fraud_probability":
		if !sig.HasFraud {
			return 0
		}
		return sig.FraudProbability
	case "spam_probability":
		if !sig.HasSpam {
			return 0
		}
		return sig.SpamProbability
	case "bot_probability":
		if !sig.HasBot {
			return 0.55
		}
		return sig.BotProbability
	case "anomaly_score":
		if !sig.HasAnomaly {
			return 0
		}
		return sig.AnomalyScore
	case "agent_behavior_risk":
		if !sig.HasAgent {
			return 0.6
		}
		return sig.AgentBehaviorRisk
	case "human_probability":
		if !sig.HasHuman {
			return 0.3
		}
		return sig.HumanProbability
	default:
		return 0
	}
}

func (e *Engine) evalCondition(fieldVal float64, operator string, threshold interface{}) bool {
	var thr float64
	switch v := threshold.(type) {
	case float64:
		thr = v
	case int:
		thr = float64(v)
	case int64:
		thr = float64(v)
	default:
		return false
	}

	switch operator {
	case "gt":
		return fieldVal > thr
	case "gte":
		return fieldVal >= thr
	case "lt":
		return fieldVal < thr
	case "lte":
		return fieldVal <= thr
	case "eq":
		return fieldVal == thr
	}
	return false
}

func (e *Engine) loadPolicies(ctx context.Context, orgID string) ([]domain.Policy, error) {
	rows, err := e.db.Query(ctx, `
		SELECT id, organization_id, name, conditions, condition_logic, action, priority, enabled, version
		FROM policies
		WHERE organization_id = $1 AND enabled = true
		ORDER BY priority ASC`, orgID)
	if err != nil {
		return nil, fmt.Errorf("querying policies: %w", err)
	}
	defer rows.Close()

	var policies []domain.Policy
	for rows.Next() {
		var pol domain.Policy
		var conditionsJSON []byte
		if err := rows.Scan(
			&pol.ID, &pol.OrganizationID, &pol.Name,
			&conditionsJSON, &pol.ConditionLogic,
			&pol.Action, &pol.Priority, &pol.Enabled, &pol.Version,
		); err != nil {
			continue
		}
		policies = append(policies, pol)
	}
	return policies, nil
}

func (e *Engine) buildReasons(pol domain.Policy, trust domain.TrustScore, risk domain.RiskScore) []string {
	return []string{
		fmt.Sprintf("Policy '%s' triggered", pol.Name),
		fmt.Sprintf("Trust score: %.0f, Risk score: %.0f", trust.Score, risk.Score),
	}
}

func (e *Engine) defaultDecision(trust domain.TrustScore, risk domain.RiskScore, sig domain.PolicySignals) domain.PolicyDecision {
	policies := defaultPolicies()
	for _, pol := range policies {
		if e.matches(pol, trust, risk, sig) {
			return domain.PolicyDecision{
				Triggered:  true,
				Action:     pol.Action,
				PolicyName: pol.Name,
				Reasons:    e.buildReasons(pol, trust, risk),
			}
		}
	}
	return domain.PolicyDecision{
		Triggered:  false,
		Action:     domain.PolicyActionAllow,
		PolicyName: "default_allow",
	}
}

// defaultPolicies returns built-in system-level policies.
func defaultPolicies() []domain.Policy {
	return []domain.Policy{
		{
			ID:             "sys_fraud_block",
			Name:           "Block High Fraud Probability",
			Enabled:        true,
			Priority:       988,
			ConditionLogic: "AND",
			Action:         domain.PolicyActionBlock,
			Conditions: []domain.PolicyCondition{
				{Field: "fraud_probability", Operator: "gte", Value: calibration.Get().FraudBlock},
			},
		},
		{
			ID:             "sys_spam_block",
			Name:           "Block High Spam Probability",
			Enabled:        true,
			Priority:       989,
			ConditionLogic: "AND",
			Action:         domain.PolicyActionBlock,
			Conditions: []domain.PolicyCondition{
				{Field: "spam_probability", Operator: "gte", Value: float64(0.8)},
			},
		},
		{
			ID:             "sys_agent_block",
			Name:           "Block High-Risk Agent",
			Enabled:        true,
			Priority:       987,
			ConditionLogic: "AND",
			Action:         domain.PolicyActionBlock,
			Conditions: []domain.PolicyCondition{
				{Field: "agent_behavior_risk", Operator: "gte", Value: float64(85)},
			},
		},
		{
			ID:             "sys_deepfake_block",
			Name:           "Block High Deepfake Risk",
			Enabled:        true,
			Priority:       990,
			ConditionLogic: "AND",
			Action:         domain.PolicyActionBlock,
			Conditions: []domain.PolicyCondition{
				{Field: "deepfake_risk", Operator: "gte", Value: calibration.Get().DeepfakeBlock},
			},
		},
		{
			ID:             "sys_low_human_verify",
			Name:           "Verify Low Human Probability",
			Enabled:        true,
			Priority:       995,
			ConditionLogic: "AND",
			Action:         domain.PolicyActionVerify,
			Conditions: []domain.PolicyCondition{
				{Field: "human_probability", Operator: "lt", Value: calibration.Get().HumanVerifyBelow},
			},
		},
		{
			ID:             "sys_integrity_review",
			Name:           "Review Low Interview Integrity",
			Enabled:        true,
			Priority:       998,
			ConditionLogic: "AND",
			Action:         domain.PolicyActionReview,
			Conditions: []domain.PolicyCondition{
				{Field: "integrity_score", Operator: "lt", Value: calibration.Get().IntegrityReviewBelow},
			},
		},
		{
			ID:             "sys_critical_block",
			Name:           "Block Critical Risk",
			Enabled:        true,
			Priority:       1000,
			ConditionLogic: "AND",
			Action:         domain.PolicyActionBlock,
			Conditions: []domain.PolicyCondition{
				{Field: "risk_score", Operator: "gte", Value: float64(90)},
			},
		},
		{
			ID:             "sys_high_verify",
			Name:           "Verify High Risk",
			Enabled:        true,
			Priority:       1001,
			ConditionLogic: "AND",
			Action:         domain.PolicyActionVerify,
			Conditions: []domain.PolicyCondition{
				{Field: "risk_score", Operator: "gte", Value: float64(70)},
			},
		},
		{
			ID:             "sys_low_trust_review",
			Name:           "Review Low Trust",
			Enabled:        true,
			Priority:       1002,
			ConditionLogic: "AND",
			Action:         domain.PolicyActionReview,
			Conditions: []domain.PolicyCondition{
				{Field: "trust_score", Operator: "lt", Value: float64(40)},
			},
		},
	}
}
