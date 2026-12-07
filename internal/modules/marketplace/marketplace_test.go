package marketplace

import (
	"testing"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

func TestFalseSignalValuesDoNotIncreaseRisk(t *testing.T) {
	result := Evaluate(&domain.Session{}, []*domain.Event{
		{Type: domain.EventTypeSuspiciousActivity, Data: map[string]interface{}{"review_manipulation": false}},
		{Type: domain.EventTypeCustom, Data: map[string]interface{}{
			"fake_review":          false,
			"payment_fraud":        false,
			"coordinated_activity": false,
		}},
	}, nil, RoleSeller)

	if result.ReviewIntegrity != 85 {
		t.Fatalf("false review signals changed integrity to %.1f", result.ReviewIntegrity)
	}
	if result.FraudProbability != 0.3 {
		t.Fatalf("false fraud signals changed fraud probability to %.3f", result.FraudProbability)
	}
	if len(result.RiskFactors) != 1 || result.RiskFactors[0] != "suspicious_activity" {
		t.Fatalf("expected only the suspicious-activity factor, got %v", result.RiskFactors)
	}
}

func TestInvalidRoleRequiresReview(t *testing.T) {
	result := Evaluate(&domain.Session{}, nil, nil, RoleUnknown)
	if result.Recommendation != "review" || result.Role != string(RoleUnknown) {
		t.Fatalf("invalid role should fail closed to review, got %+v", result)
	}
}
