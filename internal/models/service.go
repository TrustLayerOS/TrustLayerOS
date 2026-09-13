package models

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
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
	Models          []Model `json:"models"`
	MLServiceOnline bool    `json:"ml_service_online"`
	MLServiceURL    string  `json:"ml_service_url,omitempty"`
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

// EnsureDefaults upserts forensic + heuristic detectors.
// Heuristic rows are labeled research, never "production ML".
func (s *Service) EnsureDefaults(ctx context.Context) error {
	now := time.Now().UTC()
	defaults := []struct {
		name, version, impl, status string
	}{
		{"fraud_detector", "heuristic-0.1.0", "heuristic", "research"},
		{"bot_detector", "heuristic-0.1.0", "heuristic", "research"},
		{"anomaly_detector", "heuristic-0.1.0", "heuristic", "research"},
		{"deepfake_detector", "onnx-0.2.0", "onnx-uncalibrated", "research"},
		{"liveness_detector", "onnx-0.2.0", "onnx-uncalibrated", "research"},
		{"voice_detector", "onnx-0.2.0", "onnx-uncalibrated", "research"},
	}

	for _, d := range defaults {
		id := "model_" + uuid.New().String()
		_, err := s.db.Exec(ctx, `
			INSERT INTO model_registry (
				id, name, version, status, traffic_weight,
				parameters, deployed_by, created_at, deployed_at, artifact_path
			) VALUES ($1, $2, $3, $4, 100, $5::jsonb, 'system', $6, $6, $7)
			ON CONFLICT (name, version) DO UPDATE SET
				status = EXCLUDED.status,
				parameters = EXCLUDED.parameters`,
			id, d.name, d.version, d.status,
			fmt.Sprintf(`{"implementation":%q,"source":"ml_service","label":"heuristic or uncalibrated OSS — not production ML"}`, d.impl),
			now, "ml://"+d.name,
		)
		if err != nil {
			return fmt.Errorf("seeding %s: %w", d.name, err)
		}
	}

	_, _ = s.db.Exec(ctx, `
		UPDATE model_registry
		SET status = 'research'
		WHERE version LIKE 'heuristic-%' AND status = 'production'
	`)
	return nil
}

// List returns all models grouped by name.
func (s *Service) List(ctx context.Context) ([]Model, error) {
	_ = s.EnsureDefaults(ctx)

	rows, err := s.db.Query(ctx, `
		SELECT name, version, status, traffic_weight,
		       precision_score, recall_score, f1_score, auc_roc, false_pos_rate,
		       created_at, deployed_at, artifact_path,
		       COALESCE(parameters->>'implementation', '')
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
				"version":        v.Version,
				"implementation": v.Implementation,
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

// WithStatus returns models plus live ML service reachability.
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
	}, nil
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
