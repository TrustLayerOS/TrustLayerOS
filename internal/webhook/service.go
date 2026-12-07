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
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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
	db         webhookDB
	httpClient *http.Client
	logger     *zap.Logger
}

type webhookDB interface {
	Exec(context.Context, string, ...interface{}) (pgconn.CommandTag, error)
	Query(context.Context, string, ...interface{}) (pgx.Rows, error)
	QueryRow(context.Context, string, ...interface{}) pgx.Row
}

func NewService(db *pgxpool.Pool, logger *zap.Logger) *Service {
	return &Service{
		db:         db,
		httpClient: newWebhookHTTPClient(),
		logger:     logger,
	}
}

// Register creates a new webhook endpoint for an organization.
func (s *Service) Register(ctx context.Context, orgID, url string, events []string) (*domain.WebhookEndpoint, error) {
	if err := validateWebhookURL(url); err != nil {
		return nil, err
	}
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

// List returns an organization's webhooks without exposing signing secrets.
func (s *Service) List(ctx context.Context, orgID string) ([]*domain.WebhookEndpoint, error) {
	return s.listEndpoints(ctx, orgID, false)
}

func (s *Service) listEndpoints(ctx context.Context, orgID string, includeSecrets bool) ([]*domain.WebhookEndpoint, error) {
	query := `
		SELECT id, organization_id, url, events, active, created_at
		FROM webhooks WHERE organization_id = $1`
	if includeSecrets {
		query = `
			SELECT id, organization_id, url, events, secret, active, created_at
			FROM webhooks WHERE organization_id = $1`
	}

	rows, err := s.db.Query(ctx, query, orgID)
	if err != nil {
		return nil, fmt.Errorf("querying webhooks: %w", err)
	}
	defer rows.Close()

	var endpoints []*domain.WebhookEndpoint
	for rows.Next() {
		ep := &domain.WebhookEndpoint{}
		var eventsJSON []byte
		if includeSecrets {
			err = rows.Scan(&ep.ID, &ep.OrganizationID, &ep.URL, &eventsJSON, &ep.Secret, &ep.Active, &ep.CreatedAt)
		} else {
			err = rows.Scan(&ep.ID, &ep.OrganizationID, &ep.URL, &eventsJSON, &ep.Active, &ep.CreatedAt)
		}
		if err != nil {
			return nil, fmt.Errorf("scanning webhook: %w", err)
		}
		if err := json.Unmarshal(eventsJSON, &ep.Events); err != nil {
			return nil, fmt.Errorf("decoding events for webhook %s: %w", ep.ID, err)
		}
		endpoints = append(endpoints, ep)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating webhooks: %w", err)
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
	if err != nil {
		return nil, fmt.Errorf("checking webhook ownership: %w", err)
	}
	if count == 0 {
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
			return nil, fmt.Errorf("scanning webhook delivery: %w", err)
		}
		if len(payloadJSON) > 0 {
			if err := json.Unmarshal(payloadJSON, &d.Payload); err != nil {
				return nil, fmt.Errorf("decoding payload for webhook delivery %s: %w", d.ID, err)
			}
		}
		deliveries = append(deliveries, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating webhook deliveries: %w", err)
	}
	return deliveries, nil
}

// Dispatch sends a webhook event to all matching endpoints for an org.
func (s *Service) Dispatch(ctx context.Context, orgID, eventType string, payload map[string]interface{}) {
	endpoints, err := s.listEndpoints(ctx, orgID, true)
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
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	deliveryID := "whdel_" + uuid.New().String()
	deliveryPayload := map[string]interface{}{
		"id":        deliveryID,
		"type":      eventType,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"data":      payload,
	}

	body, err := json.Marshal(deliveryPayload)
	if err != nil {
		s.logger.Error("marshalling webhook payload", zap.Error(err))
		return
	}

	createdAt := time.Now().UTC()
	_, err = s.db.Exec(ctx, `
		INSERT INTO webhook_deliveries (id, webhook_id, event_type, payload, status, attempts, created_at)
		VALUES ($1, $2, $3, $4, 'pending', 0, $5)`,
		deliveryID, ep.ID, eventType, body, createdAt,
	)
	if err != nil {
		s.logger.Error("recording webhook delivery",
			zap.String("delivery", deliveryID),
			zap.String("endpoint", ep.ID),
			zap.Error(err),
		)
		return
	}

	for attempt := 1; attempt <= maxRetries; attempt++ {
		attemptedAt := time.Now().UTC()
		if _, updateErr := s.db.Exec(ctx, `
			UPDATE webhook_deliveries
			SET attempts = $1, last_attempt = $2
			WHERE id = $3`,
			attempt, attemptedAt, deliveryID,
		); updateErr != nil {
			s.logger.Error("recording webhook delivery attempt",
				zap.String("delivery", deliveryID),
				zap.Int("attempt", attempt),
				zap.Error(updateErr),
			)
		}

		err = s.deliver(ctx, ep, body)
		if err == nil {
			if _, updateErr := s.db.Exec(ctx, `
				UPDATE webhook_deliveries SET status = 'delivered' WHERE id = $1`,
				deliveryID,
			); updateErr != nil {
				s.logger.Error("recording successful webhook delivery",
					zap.String("delivery", deliveryID),
					zap.Error(updateErr),
				)
			}
			s.logger.Info("webhook delivered",
				zap.String("delivery", deliveryID),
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

	if _, updateErr := s.db.Exec(ctx, `
		UPDATE webhook_deliveries SET status = 'failed' WHERE id = $1`,
		deliveryID,
	); updateErr != nil {
		s.logger.Error("recording failed webhook delivery",
			zap.String("delivery", deliveryID),
			zap.Error(updateErr),
		)
	}
	s.logger.Error("webhook delivery permanently failed",
		zap.String("delivery", deliveryID),
		zap.String("endpoint", ep.ID),
		zap.String("event", eventType),
	)
}

func (s *Service) deliver(ctx context.Context, ep *domain.WebhookEndpoint, body []byte) error {
	if err := validateWebhookURL(ep.URL); err != nil {
		return fmt.Errorf("validating webhook destination: %w", err)
	}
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
