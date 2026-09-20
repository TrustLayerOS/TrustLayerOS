package evaluate

import (
	"context"
	"time"

	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/engine/modules"
	"github.com/trustlayer/trustlayeros/internal/engine/policy"
	"github.com/trustlayer/trustlayeros/internal/engine/risk"
	"github.com/trustlayer/trustlayeros/internal/engine/trust"
	"github.com/trustlayer/trustlayeros/internal/reputation"
	"github.com/trustlayer/trustlayeros/internal/uniqueness"
)

// Service runs trust + risk + shield modules + policy in one shot.
type Service struct {
	Trust       *trust.Scorer
	Risk        *risk.Scorer
	Policy      *policy.Engine
	Reputation  *reputation.Service
	Modules     *modules.Runner
	Uniqueness  *uniqueness.Service
}

func New(
	trustScorer *trust.Scorer,
	riskScorer *risk.Scorer,
	policyEngine *policy.Engine,
	reputationSvc *reputation.Service,
	moduleRunner *modules.Runner,
) *Service {
	return &Service{
		Trust:      trustScorer,
		Risk:       riskScorer,
		Policy:     policyEngine,
		Reputation: reputationSvc,
		Modules:    moduleRunner,
	}
}

// WithUniqueness attaches org-scoped soft uniqueness (repeat-attacker signals).
func (s *Service) WithUniqueness(u *uniqueness.Service) *Service {
	s.Uniqueness = u
	return s
}

// Run scores a session and returns the public evaluation payload.
func (s *Service) Run(
	ctx context.Context,
	orgID string,
	sess *domain.Session,
	events []*domain.Event,
	requested []string,
) domain.EvaluationResult {
	var rep *domain.ReputationRecord
	if s.Reputation != nil && sess.UserID != "" {
		rep, _ = s.Reputation.Get(ctx, domain.ReputationEntityUser, sess.UserID)
	}

	trustScore := s.Trust.Score(events, rep)
	riskScore := s.Risk.Score(events, rep)

	var bundle modules.Bundle
	if s.Modules != nil {
		bundle = s.Modules.Run(ctx, sess, events, requested)
	}

	// Org-scoped soft uniqueness: never global / iris personhood.
	if s.Uniqueness != nil && orgID != "" {
		signals := s.Uniqueness.Lookup(ctx, orgID, events, sess.Metadata)
		for _, sig := range signals {
			if sig.HitCount >= 1 && sig.RiskScore >= 55 {
				bundle.Reasons = append(bundle.Reasons, "org_repeat_attacker_"+sig.Type)
				bundle.HumanProbability = clamp01(bundle.HumanProbability - 0.12)
				if riskScore.Score < sig.RiskScore {
					riskScore.Score = sig.RiskScore
				}
				riskScore.PrimaryFactors = append(riskScore.PrimaryFactors, "org_repeat_attacker_"+sig.Type)
			}
		}
	}

	signals := domain.PolicySignals{
		HumanProbability: bundle.HumanProbability,
		DeepfakeRisk:     bundle.DeepfakeRisk,
		IntegrityScore:   bundle.IntegrityScore,
		HasHuman:         bundle.RanDeepfake || bundle.RanBot || bundle.RanInterview,
		HasDeepfake:      bundle.RanDeepfake,
		HasIntegrity:     bundle.RanInterview,
		HasFraud:         bundle.RanFraud,
		HasSpam:          bundle.RanSpam,
		HasBot:           bundle.RanBot,
		HasAnomaly:       bundle.RanAnomaly,
		HasAgent:         bundle.RanAgent,
	}
	if bundle.Fraud != nil {
		signals.FraudProbability = bundle.Fraud.FraudProbability
	}
	if bundle.Spam != nil {
		signals.SpamProbability = bundle.Spam.SpamProbability
	}
	if bundle.Bot != nil {
		signals.BotProbability = bundle.Bot.BotProbability
	}
	if bundle.Anomaly != nil {
		signals.AnomalyScore = bundle.Anomaly.AnomalyScore
	}
	if bundle.Agent != nil {
		signals.AgentBehaviorRisk = bundle.Agent.BehaviorRisk
	}

	decision, _ := s.Policy.Evaluate(ctx, orgID, trustScore, riskScore, signals)

	result := BuildResult(sess, trustScore, riskScore, decision, bundle)

	if s.Uniqueness != nil && orgID != "" {
		_ = s.Uniqueness.RecordFromSession(ctx, orgID, sess.ID, events, sess.Metadata, result.DeepfakeRisk, result.RiskScore.Score)
	}

	return result
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func BuildResult(
	sess *domain.Session,
	ts domain.TrustScore,
	rs domain.RiskScore,
	decision domain.PolicyDecision,
	bundle modules.Bundle,
) domain.EvaluationResult {
	explanation := append([]string{}, ts.Reasons...)
	if len(rs.PrimaryFactors) > 0 {
		explanation = append(explanation, rs.PrimaryFactors...)
	}
	reasons := bundle.Reasons
	if len(reasons) == 0 {
		reasons = explanation
	}

	return domain.EvaluationResult{
		SessionID:        sess.ID,
		HumanProbability: bundle.HumanProbability,
		DeepfakeRisk:     bundle.DeepfakeRisk,
		IntegrityScore:   bundle.IntegrityScore,
		Recommendation:   recommendationOf(decision.Action),
		Reasons:          reasons,
		Confidence:       bundle.Confidence,
		TrustScore:       ts,
		RiskScore:        rs,
		Explanation:      explanation,
		PolicyActions:    []domain.PolicyAction{decision.Action},
		Modules: domain.EvaluationModules{
			Interview: bundle.Interview,
			Deepfake:  bundle.Deepfake,
			Bot:       bundle.Bot,
			Fraud:     bundle.Fraud,
			Anomaly:   bundle.Anomaly,
			Spam:      bundle.Spam,
			Agent:     bundle.Agent,
		},
		CreatedAt: time.Now().UTC(),
	}
}

func recommendationOf(action domain.PolicyAction) domain.Recommendation {
	switch action {
	case domain.PolicyActionBlock:
		return domain.RecommendationBlock
	case domain.PolicyActionVerify:
		return domain.RecommendationVerify
	case domain.PolicyActionReview:
		return domain.RecommendationReview
	case domain.PolicyActionAlert:
		return domain.RecommendationMonitor
	default:
		return domain.RecommendationAllow
	}
}
