package evaluate

import (
	"testing"

	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/engine/modules"
)

func TestRecommendationOf(t *testing.T) {
	if recommendationOf(domain.PolicyActionBlock) != domain.RecommendationBlock {
		t.Fatal("block")
	}
	if recommendationOf(domain.PolicyActionAllow) != domain.RecommendationAllow {
		t.Fatal("allow")
	}
	if recommendationOf(domain.PolicyActionReview) != domain.RecommendationReview {
		t.Fatal("review")
	}
}

func TestBuildResultSurfacesHumanProbability(t *testing.T) {
	sess := &domain.Session{ID: "sess_1"}
	bundle := modules.Bundle{
		HumanProbability: 0.91,
		DeepfakeRisk:     0.08,
		IntegrityScore:   82,
		Reasons:          []string{"liveness_passed"},
		Confidence:       0.8,
	}
	out := BuildResult(sess, domain.TrustScore{Score: 80}, domain.RiskScore{Score: 10}, domain.PolicyDecision{Action: domain.PolicyActionAllow}, bundle)
	if out.HumanProbability != 0.91 {
		t.Fatalf("human %v", out.HumanProbability)
	}
	if out.Recommendation != domain.RecommendationAllow {
		t.Fatalf("rec %v", out.Recommendation)
	}
}

func TestBuildResultIncludesMarketplaceModule(t *testing.T) {
	sess := &domain.Session{ID: "sess_marketplace"}
	bundle := modules.Bundle{Marketplace: &domain.MarketplaceResult{
		Implementation: "heuristic",
		Role:           "seller",
		Recommendation: "verified_seller",
	}}
	out := BuildResult(sess, domain.TrustScore{}, domain.RiskScore{}, domain.PolicyDecision{
		Action: domain.PolicyActionAllow,
	}, bundle)
	if out.Modules.Marketplace == nil || out.Modules.Marketplace.Role != "seller" {
		t.Fatalf("expected marketplace result in evaluation response, got %+v", out.Modules.Marketplace)
	}
}

func TestMarketplaceDecisionOnlyEscalates(t *testing.T) {
	marketplaceResult := &domain.MarketplaceResult{Recommendation: "review"}
	decision := applyMarketplaceDecision(domain.PolicyDecision{Action: domain.PolicyActionAllow}, marketplaceResult)
	if decision.Action != domain.PolicyActionReview || !decision.Triggered {
		t.Fatalf("marketplace review should escalate allow, got %+v", decision)
	}

	decision = applyMarketplaceDecision(domain.PolicyDecision{Action: domain.PolicyActionBlock}, &domain.MarketplaceResult{
		Recommendation: "monitor",
	})
	if decision.Action != domain.PolicyActionBlock {
		t.Fatalf("marketplace monitor must not weaken a block, got %+v", decision)
	}

	decision = applyMarketplaceDecision(domain.PolicyDecision{Action: domain.PolicyActionAllow}, &domain.MarketplaceResult{
		Recommendation: "monitor",
	})
	if decision.Action != domain.PolicyActionAlert {
		t.Fatalf("marketplace monitor should map to an alert action, got %+v", decision)
	}

	decision = applyMarketplaceDecision(domain.PolicyDecision{Action: domain.PolicyActionAllow}, &domain.MarketplaceResult{
		Recommendation: "verified_seller",
	})
	if decision.Action != domain.PolicyActionAllow {
		t.Fatalf("verified marketplace result should not change policy action, got %+v", decision)
	}
}
