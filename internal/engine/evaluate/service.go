package evaluate

import (
	"context"
	"log/slog"
	"time"

	"github.com/trustlayer/trustlayeros/internal/alerts"
	"github.com/trustlayer/trustlayeros/internal/calibration"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/engine/modules"
	"github.com/trustlayer/trustlayeros/internal/engine/policy"
	"github.com/trustlayer/trustlayeros/internal/engine/risk"
	"github.com/trustlayer/trustlayeros/internal/engine/trust"
	"github.com/trustlayer/trustlayeros/internal/models"
	"github.com/trustlayer/trustlayeros/internal/modules/anomaly"
	"github.com/trustlayer/trustlayeros/internal/modules/bot"
	"github.com/trustlayer/trustlayeros/internal/modules/fraud"
	"github.com/trustlayer/trustlayeros/internal/reputation"
	"github.com/trustlayer/trustlayeros/internal/uniqueness"
)

// Service runs trust + risk + shield modules + policy in one shot.
type Service struct {
	Trust      *trust.Scorer
	Risk       *risk.Scorer
	Policy     *policy.Engine
	Reputation *reputation.Service
	Modules    *modules.Runner
	Uniqueness *uniqueness.Service
	Registry   *models.Service
	Alerts     *alerts.Service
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

// WithRegistry enables shadow scoring from the model registry (M4).
func (s *Service) WithRegistry(r *models.Service) *Service {
	s.Registry = r
	return s
}

// WithAlerts records an open alert when policy blocks, reviews, or alerts.
func (s *Service) WithAlerts(a *alerts.Service) *Service {
	s.Alerts = a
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
		bundle = s.Modules.RunWithReputation(ctx, sess, events, requested, rep)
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
	if bundle.Deepfake != nil {
		signals.VoiceCloneRisk = bundle.Deepfake.VoiceCloneRisk
	}

	decision, _ := s.Policy.Evaluate(ctx, orgID, trustScore, riskScore, signals)
	decision = applyMarketplaceDecision(decision, bundle.Marketplace)
	s.recordPolicyAlert(ctx, orgID, sess, decision, bundle, riskScore)

	result := BuildResult(sess, trustScore, riskScore, decision, bundle)
	result.Recommendation = escalateAgent(result.Recommendation, bundle.Agent)
	result.ShadowScores = s.collectShadow(ctx, sess, events)
	if len(result.ShadowScores) > 0 {
		slog.Info("shadow_model_scores",
			"session_id", sess.ID,
			"shadow", result.ShadowScores,
		)
	}

	if s.Uniqueness != nil && orgID != "" {
		_ = s.Uniqueness.RecordFromSession(ctx, orgID, sess.ID, events, sess.Metadata, result.DeepfakeRisk, result.RiskScore.Score)
	}

	return result
}

func (s *Service) collectShadow(ctx context.Context, sess *domain.Session, events []*domain.Event) map[string]interface{} {
	if s.Registry == nil {
		return nil
	}
	out := map[string]interface{}{}
	type pair struct {
		name string
		run  func() interface{}
	}
	pairs := []pair{
		{"bot_detector", func() interface{} {
			r := bot.EvaluateHeuristic(sess, events)
			return map[string]interface{}{
				"bot_probability": r.BotProbability,
				"is_bot":          r.IsBot,
				"implementation":  "heuristic",
			}
		}},
		{"fraud_detector", func() interface{} {
			r := fraud.EvaluateHeuristic(sess, events)
			return map[string]interface{}{
				"fraud_probability": r.FraudProbability,
				"implementation":    "heuristic",
			}
		}},
		{"anomaly_detector", func() interface{} {
			r := anomaly.EvaluateHeuristic(sess, events)
			return map[string]interface{}{
				"anomaly_score":  r.AnomalyScore,
				"is_anomaly":     r.IsAnomaly,
				"implementation": "heuristic",
			}
		}},
	}
	for _, p := range pairs {
		versions, err := s.Registry.ShadowVersions(ctx, p.name)
		if err != nil || len(versions) == 0 {
			continue
		}
		out[p.name] = map[string]interface{}{
			"versions": versions,
			"score":    p.run(),
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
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

	prov := make([]domain.FieldProvenance, 0, len(calibration.Provenance())+2)
	for _, p := range calibration.Provenance() {
		entry := domain.FieldProvenance{
			Field:  p.Field,
			Source: p.Source,
			Note:   p.Note,
		}
		if bundle.Deepfake != nil && (p.Field == "deepfake_risk" || p.Field == "modules.deepfake") {
			switch bundle.Deepfake.Implementation {
			case "heuristic_fallback":
				entry.Source = "heuristic_fallback"
				entry.Note = "ML did not score media; research heuristic only — do not treat as production detection"
			case "mixed":
				entry.Source = "mixed"
				entry.Note = "ONNX plus heuristic cues (lip-sync / spectral fallback); check modules.deepfake.implementation"
			}
		}
		prov = append(prov, entry)
	}
	if bundle.Agent != nil {
		prov = append(prov, domain.FieldProvenance{
			Field:  "modules.agent",
			Source: "heuristic",
			Note:   "Research rules (velocity / permissions / swarm); not a production agent defense model",
		})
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
			Interview:   bundle.Interview,
			Deepfake:    bundle.Deepfake,
			Bot:         bundle.Bot,
			Fraud:       bundle.Fraud,
			Anomaly:     bundle.Anomaly,
			Spam:        bundle.Spam,
			Agent:       bundle.Agent,
			Marketplace: bundle.Marketplace,
		},
		FieldProvenance: prov,
		CreatedAt:       time.Now().UTC(),
	}
}

func applyMarketplaceDecision(decision domain.PolicyDecision, result *domain.MarketplaceResult) domain.PolicyDecision {
	if result == nil {
		return decision
	}
	var action domain.PolicyAction
	switch result.Recommendation {
	case "block":
		action = domain.PolicyActionBlock
	case "review":
		action = domain.PolicyActionReview
	case "monitor":
		action = domain.PolicyActionAlert
	default:
		return decision
	}
	if policyActionPriority(action) <= policyActionPriority(decision.Action) {
		return decision
	}
	decision.Action = action
	decision.PolicyID = "marketplace_module"
	decision.PolicyName = "Marketplace module"
	decision.Triggered = true
	return decision
}

func policyActionPriority(action domain.PolicyAction) int {
	switch action {
	case domain.PolicyActionBlock:
		return 4
	case domain.PolicyActionReview:
		return 3
	case domain.PolicyActionVerify:
		return 2
	case domain.PolicyActionAlert:
		return 1
	default:
		return 0
	}
}

// escalateAgent surfaces the agent module decision on the public recommendation.
// A weaker policy allow does not hide restrict or block. Block is never softened.
func (s *Service) recordPolicyAlert(ctx context.Context, orgID string, sess *domain.Session, decision domain.PolicyDecision, bundle modules.Bundle, risk domain.RiskScore) {
	if s == nil || s.Alerts == nil || sess == nil {
		return
	}
	switch decision.Action {
	case domain.PolicyActionBlock, domain.PolicyActionReview, domain.PolicyActionAlert:
	default:
		return
	}
	shield := "policy"
	switch {
	case bundle.Deepfake != nil && bundle.Deepfake.VoiceCloneRisk >= 0.55:
		shield = "voice"
	case bundle.Bot != nil && bundle.Bot.IsBot:
		shield = "bot"
	case bundle.Deepfake != nil && bundle.Deepfake.DeepfakeProbability >= 0.55:
		shield = "deepfake"
	case bundle.Agent != nil && len(bundle.Agent.PermissionViolations) > 0:
		shield = "agent"
	case bundle.Marketplace != nil && (bundle.Marketplace.Recommendation == "block" ||
		bundle.Marketplace.Recommendation == "review" || bundle.Marketplace.Recommendation == "monitor"):
		shield = "marketplace"
	}
	title := "policy " + string(decision.Action)
	if len(bundle.Reasons) > 0 {
		title = bundle.Reasons[0]
	}
	severity := "medium"
	if decision.Action == domain.PolicyActionBlock {
		severity = "high"
	}
	s.Alerts.RecordDecision(ctx, orgID, sess.ID, sess.UserID, shield, title, risk.Score, bundle.Reasons, severity)
}

func escalateAgent(current domain.Recommendation, agentResult *domain.AgentResult) domain.Recommendation {
	if agentResult == nil {
		return current
	}
	switch agentResult.Recommendation {
	case "block":
		return domain.RecommendationBlock
	case "restrict":
		if current != domain.RecommendationBlock {
			return domain.RecommendationRestrict
		}
	}
	return current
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
