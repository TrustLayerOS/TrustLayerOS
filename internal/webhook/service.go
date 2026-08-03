package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"go.uber.org/zap"
)

const (
	signatureHeader = "X-TrustLayer-Signature"
	timestampHeader = "X-TrustLayer-Timestamp"
	maxRetries      = 3
)

// Service handles webhook registration and delivery.
type Service struct {
	db         *pgxpool.Pool
	httpClient *http.Client
	logger     *zap.Logger
}

func NewService(db *pgxpool.Pool, logger *zap.Logger) *Service {
	return &Service{
		db: db,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		logger: logger,
	}
}

// Register creates a new webhook endpoint for an organization.
func (s *Service) Register(ctx context.Context, orgID, url string, events []string) (*domain.WebhookEndpoint, error) {
	secret, err := generateSecret()
	if err != nil {
		return nil, fmt.Errorf("generating webhook secret: %w", err)
	}

	endpoint := &domain.WebhookEndpoint{
		ID:             "wh_" + uuid.New().String(),
		OrganizationID: orgID,
		URL:            url,
		Events:         events,
		Secret:         secret,
		Active:         true,
		CreatedAt:      time.Now().UTC(),
	}

	eventsJSON, _ := json.Marshal(events)
	_, err = s.db.Exec(ctx, `
		INSERT INTO webhooks (id, organization_id, url, events, secret, active, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		endpoint.ID, endpoint.OrganizationID, endpoint.URL,
		eventsJSON, endpoint.Secret, endpoint.Active, endpoint.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("inserting webhook: %w", err)
	}

	return endpoint, nil
}

// List returns all active webhooks for an organization.
func (s *Service) List(ctx context.Context, orgID string) ([]*domain.WebhookEndpoint, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, organization_id, url, events, active, created_at
		FROM webhooks WHERE organization_id = $1`,
		orgID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var endpoints []*domain.WebhookEndpoint
	for rows.Next() {
		ep := &domain.WebhookEndpoint{}
		var eventsJSON []byte
		if err := rows.Scan(&ep.ID, &ep.OrganizationID, &ep.URL, &eventsJSON, &ep.Active, &ep.CreatedAt); err != nil {
			continue
		}
		_ = json.Unmarshal(eventsJSON, &ep.Events)
		// Never return the secret in list responses
		ep.Secret = ""
		endpoints = append(endpoints, ep)
	}
	return endpoints, nil
}

// Delete removes a webhook endpoint.
func (s *Service) Delete(ctx context.Context, orgID, webhookID string) error {
	_, err := s.db.Exec(ctx,
		"DELETE FROM webhooks WHERE id = $1 AND organization_id = $2",
		webhookID, orgID,
	)
	return err
}

// ListDeliveries returns paginated delivery history for a webhook.
func (s *Service) ListDeliveries(ctx context.Context, orgID, webhookID string, limit, offset int) ([]*domain.WebhookDelivery, error) {
	// First verify the webhook belongs to this org
	var count int
	err := s.db.QueryRow(ctx,
		"SELECT COUNT(*) FROM webhooks WHERE id = $1 AND organization_id = $2",
		webhookID, orgID,
	).Scan(&count)
	if err != nil || count == 0 {
		return nil, fmt.Errorf("webhook not found")
	}

	rows, err := s.db.Query(ctx, `
		SELECT id, webhook_id, event_type, payload, status, attempts, last_attempt, created_at
		FROM webhook_deliveries
		WHERE webhook_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`,
		webhookID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deliveries []*domain.WebhookDelivery
	for rows.Next() {
		d := &domain.WebhookDelivery{}
		var payloadJSON []byte
		if err := rows.Scan(
			&d.ID, &d.WebhookID, &d.EventType,
			&payloadJSON, &d.Status, &d.Attempts,
			&d.LastAttempt, &d.CreatedAt,
		); err != nil {
			continue
		}
		if len(payloadJSON) > 0 {
			_ = json.Unmarshal(payloadJSON, &d.Payload)
		}
		deliveries = append(deliveries, d)
	}
	return deliveries, nil
}

// Dispatch sends a webhook event to all matching endpoints for an org.
func (s *Service) Dispatch(ctx context.Context, orgID, eventType string, payload map[string]interface{}) {
	endpoints, err := s.List(ctx, orgID)
	if err != nil {
		s.logger.Error("listing webhooks for dispatch", zap.Error(err))
		return
	}

	for _, ep := range endpoints {
		if !ep.Active {
			continue
		}
		if !s.shouldDeliver(ep, eventType) {
			continue
		}
		go s.deliverWithRetry(ep, eventType, payload)
	}
}

func (s *Service) shouldDeliver(ep *domain.WebhookEndpoint, eventType string) bool {
	if len(ep.Events) == 0 {
		return true // deliver all events
	}
	for _, e := range ep.Events {
		if e == eventType || e == "*" {
			return true
		}
	}
	return false
}

func (s *Service) deliverWithRetry(ep *domain.WebhookEndpoint, eventType string, payload map[string]interface{}) {
	ctx := context.Background()

	deliveryPayload := map[string]interface{}{
		"id":        "whdel_" + uuid.New().String(),
		"type":      eventType,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"data":      payload,
	}

	body, err := json.Marshal(deliveryPayload)
	if err != nil {
		s.logger.Error("marshalling webhook payload", zap.Error(err))
		return
	}

	for attempt := 1; attempt <= maxRetries; attempt++ {
		err = s.deliver(ctx, ep, body)
		if err == nil {
			s.logger.Info("webhook delivered",
				zap.String("endpoint", ep.ID),
				zap.String("event", eventType),
				zap.Int("attempt", attempt),
			)
			return
		}

		s.logger.Warn("webhook delivery failed",
			zap.String("endpoint", ep.ID),
			zap.Int("attempt", attempt),
			zap.Error(err),
		)

		if attempt < maxRetries {
			// Exponential backoff: 1s, 4s, 9s
			backoff := time.Duration(attempt*attempt) * time.Second
			time.Sleep(backoff)
		}
	}

	s.logger.Error("webhook delivery permanently failed",
		zap.String("endpoint", ep.ID),
		zap.String("event", eventType),
	)
}

func (s *Service) deliver(ctx context.Context, ep *domain.WebhookEndpoint, body []byte) error {
	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	sig := computeSignature(ep.Secret, timestamp, body)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ep.URL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(signatureHeader, "sha256="+sig)
	req.Header.Set(timestampHeader, timestamp)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("sending webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook endpoint returned %d", resp.StatusCode)
	}
	return nil
}

// computeSignature generates HMAC-SHA256 signature for webhook payloads.
func computeSignature(secret, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func generateSecret() (string, error) {
	return uuid.New().String() + uuid.New().String(), nil
}
