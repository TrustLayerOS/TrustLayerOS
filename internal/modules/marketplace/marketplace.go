package marketplace

import (
	"math"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

// ParticipantRole distinguishes buyer from seller evaluation.
type ParticipantRole string

const (
	RoleSeller  ParticipantRole = "seller"
	RoleBuyer   ParticipantRole = "buyer"
	RoleUnknown ParticipantRole = "unknown"
)

type MarketplaceResult = domain.MarketplaceResult

// Evaluate assesses a marketplace participant's trustworthiness.
func Evaluate(
	session *domain.Session,
	events []*domain.Event,
	reputation *domain.ReputationRecord,
	role ParticipantRole,
) MarketplaceResult {
	if role != RoleBuyer && role != RoleSeller {
		return MarketplaceResult{
			Implementation: "heuristic",
			Role:           string(RoleUnknown),
			Recommendation: "review",
			RiskFactors:    []string{"marketplace_role_invalid"},
		}
	}

	baseScore := 70.0 // neutral starting point
	fraudScore := 10.0
	reviewIntegrity := 85.0
	var riskFactors []string

	for _, ev := range events {
		switch ev.Type {

		case domain.EventTypeIdentityVerified:
			baseScore = math.Min(100, baseScore+10)

		case domain.EventTypeDeviceChange:
			baseScore = math.Max(0, baseScore-15)
			fraudScore = math.Min(100, fraudScore+15)
			riskFactors = append(riskFactors, "device_change")

		case domain.EventTypeSuspiciousActivity:
			reason, _ := ev.Data["reason"].(string)
			fraudScore = math.Min(100, fraudScore+20)
			riskFactors = append(riskFactors, "suspicious_activity")
			if reason != "" {
				riskFactors = append(riskFactors, reason)
			}

			// Review manipulation signal
			if role == RoleSeller {
				if isTrueSignal(ev.Data, "review_manipulation") {
					reviewIntegrity = math.Max(0, reviewIntegrity-30)
					riskFactors = append(riskFactors, "review_manipulation_detected")
				}
			}

		case domain.EventTypeCustom:
			// Fake review signal
			if isTrueSignal(ev.Data, "fake_review") {
				reviewIntegrity = math.Max(0, reviewIntegrity-25)
				fraudScore = math.Min(100, fraudScore+20)
				riskFactors = append(riskFactors, "fake_review_detected")
			}

			// Payment fraud signal
			if isTrueSignal(ev.Data, "payment_fraud") {
				fraudScore = math.Min(100, fraudScore+35)
				riskFactors = append(riskFactors, "payment_fraud_signal")
			}

			// Coordinated campaign signal (multiple accounts, same device cluster)
			if isTrueSignal(ev.Data, "coordinated_activity") {
				fraudScore = math.Min(100, fraudScore+30)
				riskFactors = append(riskFactors, "coordinated_fraud_network")
			}
		}
	}

	// Apply reputation modifier
	if reputation != nil {
		repMod := (reputation.Score - 50) * 0.3 // -15 to +15 range
		baseScore = math.Max(0, math.Min(100, baseScore+repMod))
		if reputation.Score < 20 {
			riskFactors = append(riskFactors, "very_low_reputation")
			fraudScore = math.Min(100, fraudScore+25)
		}
	}

	// Final trust score accounts for fraud risk
	trustScore := math.Max(0, baseScore-(fraudScore*0.4))

	recommendation := classifyMarketplaceRecommendation(trustScore, fraudScore, role)

	return MarketplaceResult{
		Implementation:   "heuristic",
		TrustScore:       math.Round(trustScore*10) / 10,
		Role:             string(role),
		Recommendation:   recommendation,
		RiskFactors:      riskFactors,
		FraudProbability: math.Round((fraudScore/100)*1000) / 1000,
		ReviewIntegrity:  math.Round(reviewIntegrity*10) / 10,
	}
}

func isTrueSignal(data map[string]interface{}, key string) bool {
	value, ok := data[key].(bool)
	return ok && value
}

func classifyMarketplaceRecommendation(trust, fraud float64, role ParticipantRole) string {
	switch {
	case fraud >= 80 || trust < 20:
		return "block"
	case fraud >= 55 || trust < 40:
		return "review"
	case trust < 60:
		return "monitor"
	default:
		if role == RoleSeller {
			return "verified_seller"
		}
		return "verified_buyer"
	}
}
