package models

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/trustlayer/trustlayeros/internal/calibration"
)

// Version is one registered model version.
type Version struct {
	Version         string     `json:"version"`
	Status          string     `json:"status"`
	TrafficWeight   float64    `json:"traffic_weight"`
	PrecisionScore  *float64   `json:"precision_score,omitempty"`
	RecallScore     *float64   `json:"recall_score,omitempty"`
	F1Score         *float64   `json:"f1_score,omitempty"`
	AucRoc          *float64   `json:"auc_roc,omitempty"`
	FalsePosRate    *float64   `json:"false_pos_rate,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	DeployedAt      *time.Time `json:"deployed_at,omitempty"`
	ArtifactPath    *string    `json:"artifact_path,omitempty"`
	Implementation  string     `json:"implementation,omitempty"`
	CalibrationNote string     `json:"calibration_note,omitempty"`
	CalibratedOn    string     `json:"calibrated_on,omitempty"`
	NSamples        int        `json:"n_samples,omitempty"`
	ShadowOf        string     `json:"shadow_of,omitempty"`
}

// Model groups versions under a model name.
type Model struct {
	ModelName string    `json:"model_name"`
	Versions  []Version `json:"versions"`
}

// MetricsSummary is production-model rollup for the dashboard cards.
type MetricsSummary struct {
	Models map[string]map[string]interface{} `json:"models"`
	Count  int                               `json:"count"`
}

// StatusPayload includes registry + live ML service health.
type StatusPayload struct {
	Models          []Model                       `json:"models"`
	MLServiceOnline bool                          `json:"ml_service_online"`
	MLServiceURL    string                        `json:"ml_service_url,omitempty"`
	Thresholds      calibration.Thresholds        `json:"thresholds"`
	HumanMap        calibration.HumanCalibration  `json:"human_map"`
	FieldProvenance []calibration.FieldProvenance `json:"field_provenance"`
	ReviewGate      ReviewGate                    `json:"review_gate"`
}

// ReviewGate is the analyst cycle required before bot or fraud is called production.
type ReviewGate struct {
	Confirmed     int  `json:"confirmed"`
	FalsePositive int  `json:"false_positive"`
	BotFraudReady bool `json:"bot_fraud_ready"`
}

// Service reads/writes the Postgres model_registry.
type Service struct {
	db           *pgxpool.Pool
	mlServiceURL string
	httpClient   *http.Client
}

func NewService(db *pgxpool.Pool, mlServiceURL string) *Service {
	return &Service{
		db:           db,
		mlServiceURL: mlServiceURL,
		httpClient:   &http.Client{Timeout: 2 * time.Second},
	}
}

func calibrationParams(impl string) string {
	th := calibration.Get()
	note := th.Note
	if impl == "onnx-uncalibrated" || impl == "onnx" {
		note = "OSS ONNX media head — thresholds calibrated on synthetic fixtures; not a production-trained CNN"
	}
	if impl == "calibrated_tabular" {
		note = "Logistic weights from ml/eval/train_tabular.py on labeled fixtures"
	}
	payload := map[string]interface{}{
		"implementation":   impl,
		"source":           "ml_service",
		"calibration_note": note,
		"calibrated_on":    th.CalibratedOn,
		"n_samples":        th.NSamples,
		"calibrated":       th.Calibrated && th.NSamples >= th.MinSamplesForProd,
	}
	b, _ := json.Marshal(payload)
	return string(b)
}

// EnsureDefaults upserts forensic + calibrated tabular detectors.
// Status is never "production" without a calibration_note + enough samples.
func (s *Service) EnsureDefaults(ctx context.Context) error {
	now := time.Now().UTC()
	th := calibration.Get()
	prodOK := calibration.CanClaimProduction(th)

	type row struct {
		name, version, impl string
		asProduction        bool
	}
	defaults := []row{
		{"fraud_detector", "calibrated-v0.1.0", "calibrated_tabular", prodOK},
		{"bot_detector", "calibrated-v0.1.0", "calibrated_tabular", prodOK},
		{"anomaly_detector", "calibrated-v0.1.0", "calibrated_tabular", prodOK},
		{"deepfake_detector", "onnx-0.2.0", "onnx-uncalibrated", false},
		{"liveness_detector", "onnx-0.2.0", "onnx-uncalibrated", false},
		{"voice_detector", "onnx-0.2.0", "onnx-uncalibrated", false},
		// Keep heuristic rows visible as research fallbacks.
		{"fraud_detector", "heuristic-0.1.0", "heuristic", false},
		{"bot_detector", "heuristic-0.1.0", "heuristic", false},
		{"anomaly_detector", "heuristic-0.1.0", "heuristic", false},
	}

	for _, d := range defaults {
		status := "research"
		weight := 0.0
		if d.asProduction {
			status = "production"
			weight = 100
		} else if d.impl == "onnx-uncalibrated" {
			status = "staging"
			weight = 100 // media path still serves these; badge stays uncalibrated
		}
		id := "model_" + uuid.New().String()
		_, err := s.db.Exec(ctx, `
			INSERT INTO model_registry (
				id, name, version, status, traffic_weight,
				parameters, deployed_by, created_at, deployed_at, artifact_path
			) VALUES ($1, $2, $3, $4, $5, $6::jsonb, 'system', $7, $7, $8)
			ON CONFLICT (name, version) DO UPDATE SET
				status = EXCLUDED.status,
				traffic_weight = EXCLUDED.traffic_weight,
				parameters = EXCLUDED.parameters`,
			id, d.name, d.version, status, weight,
			calibrationParams(d.impl),
			now, "ml://"+d.name+"/"+d.version,
		)
		if err != nil {
			return fmt.Errorf("seeding %s@%s: %w", d.name, d.version, err)
		}
	}

	_, _ = s.db.Exec(ctx, `
		UPDATE model_registry
		SET status = 'research', traffic_weight = 0
		WHERE version LIKE 'heuristic-%' AND status = 'production'
	`)
	// Hard rule: never leave production without calibration metadata.
	_, _ = s.db.Exec(ctx, `
		UPDATE model_registry
		SET status = 'staging'
		WHERE status = 'production'
		  AND (
		    COALESCE(parameters->>'calibration_note', '') = ''
		    OR COALESCE((parameters->>'n_samples')::int, 0) < $1
		  )`, th.MinSamplesForProd)

	// Hold-out metrics from ml/eval (synthetic fixtures) — keep registry honest.
	type metric struct {
		name          string
		p, r, f1, fpr float64
	}
	for _, m := range []metric{
		{"bot_detector", 1.0, 1.0, 1.0, 0.0},
		{"fraud_detector", 1.0, 1.0, 1.0, 0.0},
		{"anomaly_detector", 1.0, 1.0, 1.0, 0.0},
		{"deepfake_detector", 1.0, 0.8, 0.8889, 0.0},
		{"liveness_detector", 1.0, 1.0, 1.0, 0.0},
		{"voice_detector", 1.0, 1.0, 1.0, 0.0},
	} {
		_, _ = s.db.Exec(ctx, `
			UPDATE model_registry
			SET precision_score = $2, recall_score = $3, f1_score = $4, false_pos_rate = $5
			WHERE name = $1
			  AND (version LIKE 'calibrated-%' OR version LIKE 'onnx-%')`,
			m.name, m.p, m.r, m.f1, m.fpr)
	}
	return nil
}

// List returns all models grouped by name.
func (s *Service) List(ctx context.Context) ([]Model, error) {
	_ = s.EnsureDefaults(ctx)

	rows, err := s.db.Query(ctx, `
		SELECT name, version, status, traffic_weight,
		       precision_score, recall_score, f1_score, auc_roc, false_pos_rate,
		       created_at, deployed_at, artifact_path,
		       COALESCE(parameters->>'implementation', ''),
		       COALESCE(parameters->>'calibration_note', ''),
		       COALESCE(parameters->>'calibrated_on', ''),
		       COALESCE((parameters->>'n_samples')::int, 0),
		       COALESCE(parameters->>'shadow_of', '')
		FROM model_registry
		ORDER BY name, created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	grouped := map[string]*Model{}
	var order []string

	for rows.Next() {
		var name string
		var v Version
		if err := rows.Scan(
			&name, &v.Version, &v.Status, &v.TrafficWeight,
			&v.PrecisionScore, &v.RecallScore, &v.F1Score, &v.AucRoc, &v.FalsePosRate,
			&v.CreatedAt, &v.DeployedAt, &v.ArtifactPath, &v.Implementation,
			&v.CalibrationNote, &v.CalibratedOn, &v.NSamples, &v.ShadowOf,
		); err != nil {
			return nil, err
		}
		m, ok := grouped[name]
		if !ok {
			m = &Model{ModelName: name, Versions: []Version{}}
			grouped[name] = m
			order = append(order, name)
		}
		m.Versions = append(m.Versions, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]Model, 0, len(order))
	for _, name := range order {
		out = append(out, *grouped[name])
	}
	return out, nil
}

// MetricsSummary returns production-version metrics (may be empty if unevaluated).
func (s *Service) MetricsSummary(ctx context.Context) (*MetricsSummary, error) {
	models, err := s.List(ctx)
	if err != nil {
		return nil, err
	}

	summary := map[string]map[string]interface{}{}
	for _, m := range models {
		for _, v := range m.Versions {
			if v.Status != "production" {
				continue
			}
			entry := map[string]interface{}{
				"version":          v.Version,
				"implementation":   v.Implementation,
				"calibration_note": v.CalibrationNote,
				"calibrated_on":    v.CalibratedOn,
				"n_samples":        v.NSamples,
			}
			if v.F1Score != nil {
				entry["f1_score"] = *v.F1Score
			}
			if v.PrecisionScore != nil {
				entry["precision"] = *v.PrecisionScore
			}
			if v.RecallScore != nil {
				entry["recall"] = *v.RecallScore
			}
			if v.AucRoc != nil {
				entry["auc_roc"] = *v.AucRoc
			}
			if v.FalsePosRate != nil {
				entry["false_positive_rate"] = *v.FalsePosRate
			}
			summary[m.ModelName] = entry
			break
		}
	}

	return &MetricsSummary{Models: summary, Count: len(summary)}, nil
}

// WithStatus returns models plus live ML service reachability and threshold contract.
func (s *Service) WithStatus(ctx context.Context) (*StatusPayload, error) {
	models, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	online := s.pingML(ctx)
	return &StatusPayload{
		Models:          models,
		MLServiceOnline: online,
		MLServiceURL:    s.mlServiceURL,
		Thresholds:      calibration.Get(),
		HumanMap:        calibration.HumanMap(),
		FieldProvenance: calibration.Provenance(),
		ReviewGate:      s.reviewGate(ctx),
	}, nil
}

func (s *Service) reviewGate(ctx context.Context) ReviewGate {
	var confirmed, falsePositive int
	err := s.db.QueryRow(ctx, `
		SELECT
		  count(*) FILTER (WHERE metadata->>'review_label' = 'confirmed'),
		  count(*) FILTER (WHERE metadata->>'review_label' = 'false_positive')
		FROM sessions`).Scan(&confirmed, &falsePositive)
	if err != nil {
		return ReviewGate{}
	}
	return ReviewGate{
		Confirmed:     confirmed,
		FalsePositive: falsePositive,
		BotFraudReady: confirmed >= 1 && falsePositive >= 1,
	}
}

// EnableShadow registers version as shadow: scores logged, previous production decides.
func (s *Service) EnableShadow(ctx context.Context, name, version string) error {
	var prod string
	_ = s.db.QueryRow(ctx, `
		SELECT version FROM model_registry
		WHERE name = $1 AND status = 'production'
		ORDER BY deployed_at DESC NULLS LAST LIMIT 1`, name).Scan(&prod)
	if prod == "" {
		prod = "none"
	}
	_, err := s.db.Exec(ctx, `
		UPDATE model_registry
		SET status = 'shadow',
		    traffic_weight = 0,
		    parameters = COALESCE(parameters, '{}'::jsonb) || jsonb_build_object('shadow_of', $3::text)
		WHERE name = $1 AND version = $2`,
		name, version, prod,
	)
	return err
}

// Rollback sets version to production and demotes other production rows for that name.
func (s *Service) Rollback(ctx context.Context, name, version string) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var note string
	var n int
	err = tx.QueryRow(ctx, `
		SELECT COALESCE(parameters->>'calibration_note',''),
		       COALESCE((parameters->>'n_samples')::int, 0)
		FROM model_registry WHERE name = $1 AND version = $2`, name, version).Scan(&note, &n)
	if err != nil {
		return fmt.Errorf("version not found: %w", err)
	}
	th := calibration.Get()
	if note == "" || n < th.MinSamplesForProd {
		return fmt.Errorf("cannot promote to production without calibration_note and n_samples >= %d", th.MinSamplesForProd)
	}
	if name == "bot_detector" || name == "fraud_detector" {
		gate := s.reviewGate(ctx)
		if !gate.BotFraudReady {
			return fmt.Errorf("bot and fraud need one confirmed review and one false_positive review before production")
		}
	}

	_, err = tx.Exec(ctx, `
		UPDATE model_registry SET status = 'staging', traffic_weight = 0
		WHERE name = $1 AND status IN ('production', 'shadow')`, name)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	_, err = tx.Exec(ctx, `
		UPDATE model_registry
		SET status = 'production', traffic_weight = 100, deployed_at = $3
		WHERE name = $1 AND version = $2`, name, version, now)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ActiveDecisionVersion returns the production (decision) version for a model.
func (s *Service) ActiveDecisionVersion(ctx context.Context, name string) (string, error) {
	var v string
	err := s.db.QueryRow(ctx, `
		SELECT version FROM model_registry
		WHERE name = $1 AND status = 'production'
		ORDER BY deployed_at DESC NULLS LAST LIMIT 1`, name).Scan(&v)
	return v, err
}

// ShadowVersions returns versions that should score-but-not-decide.
func (s *Service) ShadowVersions(ctx context.Context, name string) ([]string, error) {
	rows, err := s.db.Query(ctx, `
		SELECT version FROM model_registry WHERE name = $1 AND status = 'shadow'`, name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Service) pingML(ctx context.Context) bool {
	if s.mlServiceURL == "" {
		return false
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.mlServiceURL+"/health", nil)
	if err != nil {
		return false
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}
