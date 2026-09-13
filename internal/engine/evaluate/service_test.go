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
