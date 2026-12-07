package webhook

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/trustlayer/trustlayeros/internal/domain"
	"go.uber.org/zap"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

type fixedWebhookResolver []netip.Addr

func (r fixedWebhookResolver) LookupNetIP(context.Context, string, string) ([]netip.Addr, error) {
	return r, nil
}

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
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", req.Method)
		}
		if err := json.NewDecoder(req.Body).Decode(&received); err != nil {
			t.Errorf("decode webhook payload: %v", err)
		}
		return &http.Response{
			StatusCode: http.StatusNoContent,
			Body:       io.NopCloser(strings.NewReader("")),
			Header:     make(http.Header),
			Request:    req,
		}, nil
	})}

	endpoint := &domain.WebhookEndpoint{
		ID:     "wh_test",
		URL:    "https://hooks.example.test/events",
		Secret: "test-secret",
		Active: true,
	}
	service := &Service{
		db:         store,
		httpClient: client,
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

func TestWebhookURLRejectsUnsafeTargets(t *testing.T) {
	unsafeURLs := []string{
		"http://localhost/hook",
		"http://127.0.0.1/hook",
		"https://127.0.0.1/hook",
		"http://10.0.0.1/hook",
		"http://100.64.0.1/hook",
		"http://[::1]/hook",
		"http://[fd00::1]/hook",
		"http://8.8.8.8/hook",
		"ftp://hooks.example.test/events",
		"https://user:password@hooks.example.test/events",
		"https://hooks.example.test/events#fragment",
	}
	for _, endpointURL := range unsafeURLs {
		t.Run(endpointURL, func(t *testing.T) {
			if err := validateWebhookURL(endpointURL); err == nil {
				t.Fatalf("expected unsafe URL to be rejected: %s", endpointURL)
			}
		})
	}

	if err := validateWebhookURL("https://hooks.example.test/events"); err != nil {
		t.Fatalf("valid public HTTPS endpoint rejected: %v", err)
	}
}

func TestRegisterRejectsUnsafeWebhookBeforePersistence(t *testing.T) {
	store := &webhookTestDB{}
	service := &Service{db: store}
	_, err := service.Register(context.Background(), "org_test", "https://127.0.0.1/hook", nil)
	if !errors.Is(err, ErrInvalidWebhookURL) {
		t.Fatalf("expected invalid webhook URL error, got %v", err)
	}
	if len(store.execCalls) != 0 {
		t.Fatal("invalid webhook URL must not be persisted")
	}
}

func TestWebhookDNSRejectsAnyNonPublicAnswer(t *testing.T) {
	_, err := resolvePublicWebhookHost(
		context.Background(),
		"hooks.example.test",
		fixedWebhookResolver{
			netip.MustParseAddr("203.0.113.5"),
			netip.MustParseAddr("127.0.0.1"),
		},
	)
	if err == nil {
		t.Fatal("expected mixed public/private DNS answers to be rejected")
	}
}

func TestWebhookClientDoesNotFollowRedirects(t *testing.T) {
	requests := 0
	client := newWebhookHTTPClient()
	client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		requests++
		return &http.Response{
			StatusCode: http.StatusFound,
			Header:     http.Header{"Location": []string{"http://127.0.0.1/admin"}},
			Body:       io.NopCloser(strings.NewReader("")),
			Request:    req,
		}, nil
	})
	req, err := http.NewRequest(http.MethodPost, "https://hooks.example.test/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("redirect response should be returned without following: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusFound || requests != 1 {
		t.Fatalf("expected one un-followed redirect response, got status %d after %d requests", resp.StatusCode, requests)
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
