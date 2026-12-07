package webhook

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"go.uber.org/zap"
)

type webhookExecCall struct {
	query string
	args  []interface{}
}

type webhookTestDB struct {
	execCalls []webhookExecCall
	querySQL  string
	rows      pgx.Rows
	queryErr  error
}

func (db *webhookTestDB) Exec(_ context.Context, query string, args ...interface{}) (pgconn.CommandTag, error) {
	db.execCalls = append(db.execCalls, webhookExecCall{
		query: query,
		args:  append([]interface{}(nil), args...),
	})
	return pgconn.NewCommandTag("OK"), nil
}

func (db *webhookTestDB) Query(_ context.Context, query string, _ ...interface{}) (pgx.Rows, error) {
	db.querySQL = query
	return db.rows, db.queryErr
}

func (db *webhookTestDB) QueryRow(context.Context, string, ...interface{}) pgx.Row {
	return nil
}

type webhookTestRows struct {
	values  []interface{}
	scanned bool
}

func (r *webhookTestRows) Close()                                       {}
func (r *webhookTestRows) Err() error                                   { return nil }
func (r *webhookTestRows) CommandTag() pgconn.CommandTag                { return pgconn.NewCommandTag("SELECT 1") }
func (r *webhookTestRows) FieldDescriptions() []pgconn.FieldDescription { return nil }
func (r *webhookTestRows) Next() bool {
	if r.scanned {
		return false
	}
	r.scanned = true
	return true
}
func (r *webhookTestRows) Scan(dest ...interface{}) error {
	if len(dest) != len(r.values) {
		return errors.New("unexpected scan target count")
	}
	for i, value := range r.values {
		switch target := dest[i].(type) {
		case *string:
			*target = value.(string)
		case *[]byte:
			*target = append([]byte(nil), value.([]byte)...)
		case *bool:
			*target = value.(bool)
		case *time.Time:
			*target = value.(time.Time)
		default:
			return errors.New("unexpected scan target type")
		}
	}
	return nil
}
func (r *webhookTestRows) Values() ([]interface{}, error) { return r.values, nil }
func (r *webhookTestRows) RawValues() [][]byte            { return nil }
func (r *webhookTestRows) Conn() *pgx.Conn                { return nil }

func TestDeliverWithRetryPersistsDeliveryHistory(t *testing.T) {
	store := &webhookTestDB{}
	var received map[string]interface{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Errorf("decode webhook payload: %v", err)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	endpoint := &domain.WebhookEndpoint{
		ID:     "wh_test",
		URL:    server.URL,
		Secret: "test-secret",
		Active: true,
	}
	service := &Service{
		db:         store,
		httpClient: server.Client(),
		logger:     zap.NewNop(),
	}
	service.deliverWithRetry(endpoint, "session.completed", map[string]interface{}{
		"session_id": "sess_test",
	})

	if len(store.execCalls) != 3 {
		t.Fatalf("expected insert, attempt, and success updates; got %d queries", len(store.execCalls))
	}
	if !strings.Contains(store.execCalls[0].query, "INSERT INTO webhook_deliveries") {
		t.Fatalf("first query should create delivery history, got %q", store.execCalls[0].query)
	}
	deliveryID, ok := store.execCalls[0].args[0].(string)
	if !ok || !strings.HasPrefix(deliveryID, "whdel_") {
		t.Fatalf("expected persisted delivery ID, got %#v", store.execCalls[0].args[0])
	}
	if store.execCalls[0].args[2] != "session.completed" {
		t.Fatalf("expected event type in history, got %#v", store.execCalls[0].args[2])
	}
	var persisted map[string]interface{}
	if err := json.Unmarshal(store.execCalls[0].args[3].([]byte), &persisted); err != nil {
		t.Fatalf("decode stored payload: %v", err)
	}
	if persisted["id"] != deliveryID {
		t.Fatalf("expected stored payload ID %q, got %#v", deliveryID, persisted["id"])
	}
	if !strings.Contains(store.execCalls[1].query, "SET attempts = $1, last_attempt = $2") ||
		store.execCalls[1].args[0] != 1 || store.execCalls[1].args[2] != deliveryID {
		t.Fatalf("expected first attempt to be recorded, got %+v", store.execCalls[1])
	}
	if !strings.Contains(store.execCalls[2].query, "SET status = 'delivered'") ||
		store.execCalls[2].args[0] != deliveryID {
		t.Fatalf("expected delivered status to be recorded, got %+v", store.execCalls[2])
	}
	if received["id"] != deliveryID || received["type"] != "session.completed" {
		t.Fatalf("HTTP payload and delivery history must share identity/type, got %#v", received)
	}
}

func TestWebhookListingKeepsSecretsPrivateButLoadsThemForDispatch(t *testing.T) {
	const secret = "signing-secret"
	newRows := func(includeSecret bool) pgx.Rows {
		values := []interface{}{
			"wh_test", "org_test", "https://example.test/hook",
			[]byte(`["session.completed"]`), true, time.Now().UTC(),
		}
		if includeSecret {
			values = []interface{}{
				"wh_test", "org_test", "https://example.test/hook",
				[]byte(`["session.completed"]`), secret, true, time.Now().UTC(),
			}
		}
		return &webhookTestRows{values: values}
	}
	store := &webhookTestDB{rows: newRows(false)}
	service := &Service{db: store}

	listed, err := service.List(context.Background(), "org_test")
	if err != nil {
		t.Fatalf("list webhooks: %v", err)
	}
	if len(listed) != 1 || listed[0].Secret != "" {
		t.Fatalf("public listing must not expose signing secret, got %+v", listed)
	}
	if strings.Contains(store.querySQL, "secret") {
		t.Fatalf("public listing query should not select secrets: %q", store.querySQL)
	}

	store.rows = newRows(true)
	forDelivery, err := service.listEndpoints(context.Background(), "org_test", true)
	if err != nil {
		t.Fatalf("load endpoints for delivery: %v", err)
	}
	if len(forDelivery) != 1 || forDelivery[0].Secret != secret {
		t.Fatalf("delivery listing must include its signing secret")
	}
	if !strings.Contains(store.querySQL, "secret") {
		t.Fatalf("delivery listing must select the signing secret: %q", store.querySQL)
	}
}
