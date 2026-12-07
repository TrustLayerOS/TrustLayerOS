package domain

import (
	"time"
)

// ─── Organization & Auth ──────────────────────────────────────────────────────

type Organization struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Plan      string    `json:"plan"` // free, starter, growth, enterprise
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Project struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organization_id"`
	Name           string    `json:"name"`
	CreatedAt      time.Time `json:"created_at"`
}

type APIKey struct {
	ID             string     `json:"id"`
	OrganizationID string     `json:"organization_id"`
	ProjectID      string     `json:"project_id"`
	Name           string     `json:"name"`
	KeyHash        string     `json:"-"` // stored as bcrypt hash
	KeyPrefix      string     `json:"key_prefix"`
	KeyType        APIKeyType `json:"key_type"`
	LastUsedAt     *time.Time `json:"last_used_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	RevokedAt      *time.Time `json:"revoked_at,omitempty"`
}

type APIKeyType string

const (
	APIKeyTypePublic APIKeyType = "public" // tl_public_xxx — client-side
	APIKeyTypeSecret APIKeyType = "secret" // tl_secret_xxx — server-side
)

// ─── Session ──────────────────────────────────────────────────────────────────

type SessionType string

const (
	SessionTypeAuthentication   SessionType = "authentication"
	SessionTypeInterview        SessionType = "interview"
	SessionTypeTransaction      SessionType = "transaction"
	SessionTypeAgent            SessionType = "agent"
	SessionTypeUserVerification SessionType = "user_verification"
)

type SessionStatus string

const (
	SessionStatusCreated    SessionStatus = "created"
	SessionStatusActive     SessionStatus = "active"
	SessionStatusEvaluating SessionStatus = "evaluating"
	SessionStatusCompleted  SessionStatus = "completed"
	SessionStatusExpired    SessionStatus = "expired"
)

type Session struct {
	ID             string                 `json:"id"`
	OrganizationID string                 `json:"organization_id"`
	ProjectID      string                 `json:"project_id,omitempty"`
	UserID         string                 `json:"user_id,omitempty"`
	Type           SessionType            `json:"type"`
	Status         SessionStatus          `json:"status"`
	Modules        []string               `json:"modules"`
	RiskThreshold  int                    `json:"risk_threshold"` // default 70
	TrustScore     *TrustScore            `json:"trust_score,omitempty"`
	RiskScore      *RiskScore             `json:"risk_score,omitempty"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	ExpiresAt      time.Time              `json:"expires_at"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
	CompletedAt    *time.Time             `json:"completed_at,omitempty"`
}

// ─── Events ───────────────────────────────────────────────────────────────────

type EventType string

const (
	EventTypeDeviceChange       EventType = "device_change"
	EventTypeIdentityVerified   EventType = "identity_verified"
	EventTypeFaceMatchCompleted EventType = "face_match_completed"
	EventTypeVoiceVerified      EventType = "voice_verified"
	EventTypeMouseActivity      EventType = "mouse_activity"
	EventTypeTypingPattern      EventType = "typing_pattern"
	EventTypeWindowSwitch       EventType = "window_switch"
	EventTypeLoginAttempt       EventType = "login_attempt"
	EventTypeSuspiciousActivity EventType = "suspicious_activity"
	EventTypeDeepfakeDetected   EventType = "deepfake_detected"
	EventTypeAIAssistanceSignal EventType = "ai_assistance_signal"
	EventTypeBrowserChanged     EventType = "browser_changed"
	EventTypeSessionStarted     EventType = "session_started"
	EventTypeSessionEnded       EventType = "session_ended"
	EventTypeLivenessStarted    EventType = "liveness_challenge_started"
	EventTypeLivenessPassed     EventType = "liveness_challenge_passed"
	EventTypeLivenessFailed     EventType = "liveness_challenge_failed"
	EventTypeFaceFrame          EventType = "face_frame"
	EventTypeVoiceLiveness      EventType = "voice_liveness"
	EventTypeVoiceCloneRisk     EventType = "voice_clone_risk"
	EventTypePasskeyVerified    EventType = "passkey_verified"
	EventTypeFaceReference      EventType = "face_reference"
	EventTypeBotChallengePassed EventType = "bot_challenge_passed"
	EventTypeBotChallengeFailed EventType = "bot_challenge_failed"
	EventTypeSpeakerReference   EventType = "speaker_reference"
	EventTypeCustom             EventType = "custom"
)

type Event struct {
	ID        string                 `json:"id"`
	SessionID string                 `json:"session_id"`
	OrgID     string                 `json:"org_id"`
	ProjectID string                 `json:"project_id,omitempty"`
	Type      EventType              `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Processed bool                   `json:"processed"`
	CreatedAt time.Time              `json:"created_at"`
}

// ─── Trust Score ──────────────────────────────────────────────────────────────

type TrustLevel string

const (
	TrustLevelVeryTrusted TrustLevel = "very_trusted" // 90-100
	TrustLevelTrusted     TrustLevel = "trusted"      // 70-89
	TrustLevelSuspicious  TrustLevel = "suspicious"   // 40-69
	TrustLevelHighRisk    TrustLevel = "high_risk"    // 0-39
)

type TrustScore struct {
	Score      float64         `json:"trust_score"`
	Confidence float64         `json:"confidence"`
	Level      TrustLevel      `json:"status"`
	Reasons    []string        `json:"reasons"`
	Components TrustComponents `json:"components,omitempty"`
}

type TrustComponents struct {
	IdentityScore   float64 `json:"identity_score"`
	DeviceScore     float64 `json:"device_score"`
	BehaviorScore   float64 `json:"behavior_score"`
	NetworkScore    float64 `json:"network_score"`
	ReputationScore float64 `json:"reputation_score"`
	RiskPenalty     float64 `json:"risk_penalty"`
}

// ─── Risk Score ───────────────────────────────────────────────────────────────

type RiskLevel string

const (
	RiskLevelLow      RiskLevel = "low"      // 0-20
	RiskLevelModerate RiskLevel = "moderate" // 21-50
	RiskLevelHigh     RiskLevel = "high"     // 51-80
	RiskLevelCritical RiskLevel = "critical" // 81-100
)

type RiskScore struct {
	Score          float64        `json:"risk_score"`
	Level          RiskLevel      `json:"level"`
	Factors        []string       `json:"factors"`
	Confidence     float64        `json:"confidence"`
	PrimaryFactors []string       `json:"primary_factors"`
	Dimensions     RiskDimensions `json:"dimensions,omitempty"`
}

type RiskDimensions struct {
	IdentityRisk   float64 `json:"identity_risk"`
	DeviceRisk     float64 `json:"device_risk"`
	BehaviorRisk   float64 `json:"behavior_risk"`
	NetworkRisk    float64 `json:"network_risk"`
	ReputationRisk float64 `json:"reputation_risk"`
	ContentRisk    float64 `json:"content_risk"`
}

// ─── Evaluation ───────────────────────────────────────────────────────────────

type Recommendation string

const (
	RecommendationAllow    Recommendation = "allow"
	RecommendationMonitor  Recommendation = "monitor"
	RecommendationVerify   Recommendation = "verify"
	RecommendationReview   Recommendation = "review"
	RecommendationRestrict Recommendation = "restrict"
	RecommendationBlock    Recommendation = "block"
)

type EvaluationResult struct {
	SessionID        string            `json:"session_id"`
	HumanProbability float64           `json:"human_probability"`
	DeepfakeRisk     float64           `json:"deepfake_risk"`
	IntegrityScore   float64           `json:"integrity_score"`
	Recommendation   Recommendation    `json:"recommendation"`
	Reasons          []string          `json:"reasons"`
	Confidence       float64           `json:"confidence"`
	TrustScore       TrustScore        `json:"trust_score"`
	RiskScore        RiskScore         `json:"risk_score"`
	Explanation      []string          `json:"explanation"`
	PolicyActions    []PolicyAction    `json:"policy_actions,omitempty"`
	Modules          EvaluationModules `json:"modules"`
	// FieldProvenance labels each top-level score as onnx / calibrated_tabular / rule / blend.
	FieldProvenance []FieldProvenance `json:"field_provenance,omitempty"`
	// ShadowScores are logged for shadow-registry versions; they never drive recommendation.
	ShadowScores map[string]interface{} `json:"shadow_scores,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
}

// FieldProvenance documents how an evaluate field was produced.
type FieldProvenance struct {
	Field  string `json:"field"`
	Source string `json:"source"`
	Note   string `json:"note"`
}

// EvaluationModules is the typed module block returned by POST /v1/evaluate.
type EvaluationModules struct {
	Interview   *InterviewIntegrityResult `json:"interview,omitempty"`
	Deepfake    *DeepfakeResult           `json:"deepfake,omitempty"`
	Bot         *BotResult                `json:"bot,omitempty"`
	Fraud       *FraudResult              `json:"fraud,omitempty"`
	Anomaly     *AnomalyResult            `json:"anomaly,omitempty"`
	Spam        *SpamResult               `json:"spam,omitempty"`
	Agent       *AgentResult              `json:"agent,omitempty"`
	Marketplace *MarketplaceResult        `json:"marketplace,omitempty"`
}

// PolicySignals are optional wedge scores the policy engine can key off.
type PolicySignals struct {
	HumanProbability  float64
	DeepfakeRisk      float64
	IntegrityScore    float64
	FraudProbability  float64
	SpamProbability   float64
	BotProbability    float64
	AnomalyScore      float64
	AgentBehaviorRisk float64
	VoiceCloneRisk    float64
	HasHuman          bool
	HasDeepfake       bool
	HasIntegrity      bool
	HasFraud          bool
	HasSpam           bool
	HasBot            bool
	HasAnomaly        bool
	HasAgent          bool
}

// ─── Policy ───────────────────────────────────────────────────────────────────

type PolicyAction string

const (
	PolicyActionAllow  PolicyAction = "allow"
	PolicyActionBlock  PolicyAction = "block"
	PolicyActionReview PolicyAction = "review"
	PolicyActionVerify PolicyAction = "verify"
	PolicyActionAlert  PolicyAction = "alert"
)

type PolicyCondition struct {
	Field    string      `json:"field"`    // trust_score, risk_score, module.*
	Operator string      `json:"operator"` // gt, lt, gte, lte, eq
	Value    interface{} `json:"value"`
}

type Policy struct {
	ID             string            `json:"id"`
	OrganizationID string            `json:"organization_id"`
	Name           string            `json:"name"`
	Conditions     []PolicyCondition `json:"conditions"`
	ConditionLogic string            `json:"condition_logic"` // AND, OR
	Action         PolicyAction      `json:"action"`
	Priority       int               `json:"priority"`
	Enabled        bool              `json:"enabled"`
	Version        int               `json:"version"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

type PolicyDecision struct {
	Triggered  bool         `json:"triggered"`
	Action     PolicyAction `json:"action"`
	PolicyID   string       `json:"policy_id"`
	PolicyName string       `json:"policy_name"`
	Reasons    []string     `json:"reasons"`
}

// ─── Reputation ───────────────────────────────────────────────────────────────

type ReputationEntityType string

const (
	ReputationEntityUser         ReputationEntityType = "user"
	ReputationEntityDevice       ReputationEntityType = "device"
	ReputationEntityOrganization ReputationEntityType = "organization"
	ReputationEntityNetwork      ReputationEntityType = "network"
)

type ReputationRecord struct {
	ID         string               `json:"id"`
	EntityType ReputationEntityType `json:"entity_type"`
	EntityID   string               `json:"entity_id"`
	Score      float64              `json:"score"` // 0-100
	History    []ReputationEvent    `json:"history,omitempty"`
	UpdatedAt  time.Time            `json:"updated_at"`
}

type ReputationEvent struct {
	Delta     float64   `json:"delta"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

// ─── Webhooks ─────────────────────────────────────────────────────────────────

type WebhookEndpoint struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organization_id"`
	URL            string    `json:"url"`
	Events         []string  `json:"events"`
	Secret         string    `json:"-"` // used for HMAC signing
	Active         bool      `json:"active"`
	CreatedAt      time.Time `json:"created_at"`
}

type WebhookDelivery struct {
	ID          string                 `json:"id"`
	WebhookID   string                 `json:"webhook_id"`
	EventType   string                 `json:"event_type"`
	Payload     map[string]interface{} `json:"payload"`
	Status      string                 `json:"status"` // pending, delivered, failed
	Attempts    int                    `json:"attempts"`
	LastAttempt *time.Time             `json:"last_attempt,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
}

// ─── Module Results ───────────────────────────────────────────────────────────

type ModuleResult struct {
	Module      string                 `json:"module"`
	Score       float64                `json:"score"`
	Probability float64                `json:"probability"`
	Signals     []string               `json:"signals"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

type FraudResult struct {
	FraudProbability float64  `json:"fraud_probability"`
	RiskScore        float64  `json:"risk_score"`
	Factors          []string `json:"factors"`
}

type BotResult struct {
	BotProbability   float64  `json:"bot_probability"`
	HumanProbability float64  `json:"human_probability"`
	IsBot            bool     `json:"is_bot"`
	Confidence       float64  `json:"confidence"`
	Signals          []string `json:"signals"`
}

type DeepfakeResult struct {
	DeepfakeProbability float64 `json:"deepfake_probability"`
	Confidence          float64 `json:"confidence"`
	Status              string  `json:"status"` // likely_real, suspicious, likely_deepfake
	ReplayRisk          float64 `json:"replay_risk,omitempty"`
	VoiceCloneRisk      float64 `json:"voice_clone_risk,omitempty"`
	// TemporalRisk is a frame-to-frame jump or a frozen-frame flag. Not a video network.
	TemporalRisk float64 `json:"temporal_risk,omitempty"`
	// LipSyncRisk is a heuristic when voice and face disagree. Not a lip-sync network.
	LipSyncRisk float64 `json:"lip_sync_risk,omitempty"`
	// AvSyncRisk is mouth-band motion versus audio energy on the same window.
	AvSyncRisk float64 `json:"av_sync_risk,omitempty"`
	// SpeakerMatch is cosine similarity of a spectral enrollment embedding and the probe.
	// Omitted until both clips exist. This is not an ECAPA speaker network.
	SpeakerMatch   *float64 `json:"speaker_match,omitempty"`
	LivenessPassed *bool    `json:"liveness_passed,omitempty"`
	// FaceMatch is set only when the ML service compared a reference portrait to a live crop.
	FaceMatch *float64 `json:"face_match,omitempty"`
	// Implementation is onnx | heuristic_fallback | mixed. Partners must treat
	// heuristic_fallback as pilot-only — ML was down or never scored media.
	Implementation string   `json:"implementation,omitempty"`
	Reasons        []string `json:"reasons,omitempty"`
}

type InterviewIntegrityResult struct {
	IntegrityScore          float64  `json:"integrity_score"`
	AIAssistanceProbability float64  `json:"ai_assistance_probability"`
	IdentityConsistency     float64  `json:"identity_consistency"`
	RiskFactors             []string `json:"risk_factors"`
	Recommendation          string   `json:"recommendation"` // pass, review, flag
}

type AnomalyResult struct {
	AnomalyScore float64  `json:"anomaly_score"`
	IsAnomaly    bool     `json:"is_anomaly"`
	Deviations   []string `json:"deviations"`
}

type SpamResult struct {
	SpamProbability float64  `json:"spam_probability"`
	SpamScore       float64  `json:"spam_score"`
	IsSpam          bool     `json:"is_spam"`
	Signals         []string `json:"signals"`
	Action          string   `json:"action"`
}

type AgentResult struct {
	// Implementation is always "heuristic" until a labeled agent model ships.
	Implementation       string   `json:"implementation,omitempty"`
	TrustScore           float64  `json:"trust_score"`
	IsAuthorized         bool     `json:"is_authorized"`
	OwnerVerified        bool     `json:"owner_verified"`
	BehaviorRisk         float64  `json:"behavior_risk"`
	PermissionViolations []string `json:"permission_violations"`
	Recommendation       string   `json:"recommendation"`
	Signals              []string `json:"signals"`
}

// MarketplaceResult reports a marketplace-specific recommendation and its signals.
type MarketplaceResult struct {
	Implementation   string   `json:"implementation,omitempty"`
	TrustScore       float64  `json:"trust_score"`
	Role             string   `json:"role"`
	Recommendation   string   `json:"recommendation"`
	RiskFactors      []string `json:"risk_factors"`
	FraudProbability float64  `json:"fraud_probability"`
	ReviewIntegrity  float64  `json:"review_integrity"`
}
