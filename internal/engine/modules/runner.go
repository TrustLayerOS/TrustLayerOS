package modules

import (
	"context"
	"math"
	"strings"

	"github.com/trustlayer/trustlayeros/internal/calibration"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/mlclient"
	"github.com/trustlayer/trustlayeros/internal/modules/agent"
	"github.com/trustlayer/trustlayeros/internal/modules/anomaly"
	"github.com/trustlayer/trustlayeros/internal/modules/bot"
	"github.com/trustlayer/trustlayeros/internal/modules/deepfake"
	"github.com/trustlayer/trustlayeros/internal/modules/fraud"
	"github.com/trustlayer/trustlayeros/internal/modules/interview"
	"github.com/trustlayer/trustlayeros/internal/modules/marketplace"
	"github.com/trustlayer/trustlayeros/internal/modules/spam"
)

// Runner executes shield modules requested on evaluate.
type Runner struct {
	ML *mlclient.Client
}

func NewRunner(mlServiceURL string) *Runner {
	return NewRunnerWithClient(mlclient.New(mlServiceURL))
}

// NewRunnerWithClient uses a shared ML client (token + circuit breaker).
func NewRunnerWithClient(client *mlclient.Client) *Runner {
	return &Runner{ML: client}
}

// Bundle is the combined module output plus derived top-level scores.
type Bundle struct {
	Interview        *domain.InterviewIntegrityResult
	Deepfake         *domain.DeepfakeResult
	Bot              *domain.BotResult
	Fraud            *domain.FraudResult
	Anomaly          *domain.AnomalyResult
	Spam             *domain.SpamResult
	Agent            *domain.AgentResult
	Marketplace      *domain.MarketplaceResult
	HumanProbability float64
	DeepfakeRisk     float64
	IntegrityScore   float64
	Reasons          []string
	Confidence       float64
	RanInterview     bool
	RanDeepfake      bool
	RanBot           bool
	RanFraud         bool
	RanAnomaly       bool
	RanSpam          bool
	RanAgent         bool
	RanMarketplace   bool
}

// ResolveNames maps historical session module names onto real packages.
func ResolveNames(names []string) []string {
	if len(names) == 0 {
		return []string{"interview", "deepfake", "bot"}
	}
	seen := map[string]bool{}
	var out []string
	for _, raw := range names {
		name := canonicalModule(raw)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	if len(out) == 0 {
		return []string{"interview", "deepfake", "bot"}
	}
	return out
}

func canonicalModule(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "interview", "identity", "ai_detection", "behavior":
		return "interview"
	case "deepfake", "ai_detection_media":
		return "deepfake"
	case "bot", "bot_detection":
		return "bot"
	case "fraud":
		return "fraud"
	case "anomaly":
		return "anomaly"
	case "spam":
		return "spam"
	case "agent":
		return "agent"
	case "marketplace":
		return "marketplace"
	default:
		return ""
	}
}

// Run executes the requested modules. requested may be empty — session defaults / aliases are used.
func (r *Runner) Run(ctx context.Context, session *domain.Session, events []*domain.Event, requested []string) Bundle {
	return r.RunWithReputation(ctx, session, events, requested, nil)
}

// RunWithReputation passes the session owner's reputation to modules that use it.
func (r *Runner) RunWithReputation(
	ctx context.Context,
	session *domain.Session,
	events []*domain.Event,
	requested []string,
	reputation *domain.ReputationRecord,
) Bundle {
	names := requested
	if len(names) == 0 && session != nil {
		names = session.Modules
	}
	names = ResolveNames(names)

	b := Bundle{}
	var ml *mlclient.Client
	if r != nil {
		ml = r.ML
	}

	for _, name := range names {
		switch name {
		case "interview":
			res := interview.Evaluate(session, events)
			b.Interview = &res
			b.RanInterview = true
			b.IntegrityScore = res.IntegrityScore
		case "deepfake":
			res := deepfake.Evaluate(ctx, session, events, ml)
			b.Deepfake = &res
			b.RanDeepfake = true
			b.DeepfakeRisk = res.DeepfakeProbability
		case "bot":
			res := bot.EvaluateContext(ctx, session, events)
			b.Bot = &res
			b.RanBot = true
		case "fraud":
			res := fraud.Evaluate(session, events)
			b.Fraud = &res
			b.RanFraud = true
		case "anomaly":
			res := anomaly.Evaluate(session, events)
			b.Anomaly = &res
			b.RanAnomaly = true
		case "spam":
			res := spam.Evaluate(session, events, nil)
			b.Spam = &res
			b.RanSpam = true
		case "agent":
			res := agent.EvaluateContext(ctx, session, events, nil)
			b.Agent = &res
			b.RanAgent = true
		case "marketplace":
			res := marketplace.Evaluate(session, events, reputation, marketplaceRole(session))
			b.Marketplace = &res
			b.RanMarketplace = true
		}
	}

	b.HumanProbability, b.Confidence, b.Reasons = deriveHuman(b, events)
	return b
}

func marketplaceRole(session *domain.Session) marketplace.ParticipantRole {
	if session == nil || session.Metadata == nil {
		return marketplace.RoleBuyer
	}
	value, ok := session.Metadata["marketplace_role"]
	if !ok {
		return marketplace.RoleBuyer
	}
	role, ok := value.(string)
	if !ok {
		return marketplace.RoleUnknown
	}
	switch strings.ToLower(strings.TrimSpace(role)) {
	case string(marketplace.RoleBuyer):
		return marketplace.RoleBuyer
	case string(marketplace.RoleSeller):
		return marketplace.RoleSeller
	default:
		return marketplace.RoleUnknown
	}
}

// deriveHuman combines bot inverse, interview identity, and (1 − deepfake).
// Missing modules fail closed (unknown ≠ authentic).
func deriveHuman(b Bundle, events []*domain.Event) (human, confidence float64, reasons []string) {
	if len(events) == 0 {
		reasons := []string{"insufficient_signals"}
		if b.Marketplace != nil {
			reasons = append(reasons, b.Marketplace.RiskFactors...)
		}
		return 0.25, 0.15, reasons
	}

	// Optimistic priors removed: absent bot/deepfake evidence is uncertain.
	botHuman := 0.45
	if b.Bot != nil {
		botHuman = b.Bot.HumanProbability
		reasons = append(reasons, b.Bot.Signals...)
	} else {
		reasons = append(reasons, "bot_module_skipped")
	}
	if b.Fraud != nil {
		reasons = append(reasons, b.Fraud.Factors...)
	}
	if b.Spam != nil {
		reasons = append(reasons, b.Spam.Signals...)
	}
	if b.Agent != nil {
		reasons = append(reasons, b.Agent.Signals...)
	}
	if b.Marketplace != nil {
		reasons = append(reasons, b.Marketplace.RiskFactors...)
	}
	if b.Anomaly != nil {
		reasons = append(reasons, b.Anomaly.Deviations...)
	}

	identity := 0.40
	if b.Interview != nil {
		identity = b.Interview.IdentityConsistency / 100.0
		reasons = append(reasons, b.Interview.RiskFactors...)
	}

	realMedia := 0.40
	if b.Deepfake != nil {
		realMedia = 1.0 - b.Deepfake.DeepfakeProbability
		reasons = append(reasons, b.Deepfake.Reasons...)
		if b.Deepfake.LivenessPassed != nil && *b.Deepfake.LivenessPassed {
			reasons = append(reasons, "liveness_passed")
		} else if b.Deepfake.LivenessPassed != nil && !*b.Deepfake.LivenessPassed {
			reasons = append(reasons, "liveness_failed")
		}
	} else {
		reasons = append(reasons, "deepfake_module_skipped")
	}

	if mapped, ok := calibration.ApplyHuman(botHuman, identity, realMedia); ok {
		human = mapped
	} else {
		human = botHuman*0.40 + identity*0.35 + realMedia*0.25
	}

	livenessFailed := false
	serverLivenessPassed := false
	for _, ev := range events {
		switch ev.Type {
		case domain.EventTypeLivenessFailed:
			livenessFailed = true
		case domain.EventTypeLivenessPassed:
			// Only count when server annotated pass.
			if scored, _ := ev.Data["server_scored"].(bool); scored {
				if p, ok := ev.Data["liveness_passed"].(bool); ok && p {
					serverLivenessPassed = true
				} else if p, ok := ev.Data["liveness_passed"].(bool); ok && !p {
					livenessFailed = true
				}
			}
		}
	}
	if livenessFailed || contains(reasons, "no_face") || contains(reasons, "no_face_frame") || contains(reasons, "single_frame_replay") {
		human = math.Min(human, 0.35)
		if livenessFailed && !contains(reasons, "liveness_failed") {
			reasons = append(reasons, "liveness_failed")
		}
	}
	if b.Deepfake != nil && b.Deepfake.FaceMatch != nil && *b.Deepfake.FaceMatch < 0.72 {
		human = math.Min(human, 0.40)
		if !contains(reasons, "face_mismatch") {
			reasons = append(reasons, "face_mismatch")
		}
	}
	if serverLivenessPassed && !contains(reasons, "liveness_passed") {
		reasons = append(reasons, "liveness_passed")
	}

	if !b.RanDeepfake || !b.RanBot {
		human = math.Min(human, 0.50)
		reasons = append(reasons, "incomplete_authenticity_modules")
	}

	if len(events) < 3 {
		human = math.Min(human, 0.45)
		confidence = 0.25
		reasons = append(reasons, "low_signal_volume")
	} else {
		confidence = math.Min(0.92, 0.40+float64(len(events))*0.03)
		if b.Deepfake != nil {
			confidence = math.Min(confidence, b.Deepfake.Confidence)
		}
		if b.Bot != nil {
			confidence = math.Min(confidence, b.Bot.Confidence)
		}
	}

	human = math.Max(0, math.Min(1, human))
	human = math.Round(human*1000) / 1000
	confidence = math.Round(confidence*100) / 100
	reasons = promoteAgent(uniquePreserve(reasons))
	return human, confidence, reasons
}

func promoteAgent(in []string) []string {
	var swarm, page, rest []string
	for _, s := range in {
		switch s {
		case "agent_swarm":
			swarm = append(swarm, s)
		case "agent_page_action":
			page = append(page, s)
		default:
			rest = append(rest, s)
		}
	}
	out := append(swarm, page...)
	return append(out, rest...)
}

func contains(xs []string, want string) bool {
	for _, x := range xs {
		if x == want {
			return true
		}
	}
	return false
}

func uniquePreserve(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}
