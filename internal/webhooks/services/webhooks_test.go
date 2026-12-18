package services_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
	"github.com/Mobtale/mobtale-backend/internal/webhooks/rules"
	"github.com/Mobtale/mobtale-backend/internal/webhooks/services"
)

// received is one request a test partner got.
type received struct {
	header http.Header
	body   []byte
}

// partner is a test partner backend that answers with status.
type partner struct {
	mu     sync.Mutex
	status int
	got    []received
	server *httptest.Server
}

func newPartner(t *testing.T, status int) *partner {
	t.Helper()
	p := &partner{status: status}
	p.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		p.mu.Lock()
		p.got = append(p.got, received{header: r.Header.Clone(), body: body})
		status := p.status
		p.mu.Unlock()
		w.WriteHeader(status)
	}))
	t.Cleanup(p.server.Close)
	return p
}

func (p *partner) requests() []received {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]received(nil), p.got...)
}

func enqueue(t *testing.T, pool *pgxpool.Pool, w *services.Webhooks, e models.NewEvent) {
	t.Helper()
	err := pgx.BeginFunc(context.Background(), pool, func(tx pgx.Tx) error {
		return w.Enqueue(context.Background(), tx, e, time.Now())
	})
	if err != nil {
		t.Fatal(err)
	}
}

func clock(at time.Time) func() time.Time { return func() time.Time { return at } }

func TestSetEndpointChecksAndReplaces(t *testing.T) {
	w, pool := newTestWebhooks(t, services.NewHTTPSender(true), testSettings())
	ctx := context.Background()
	publisherID := mustPublisher(t, pool)

	if _, err := w.SetEndpoint(ctx, publisherID, "prod", "https://x.invalid", time.Now()); !errors.Is(err, models.ErrInvalidEnvironment) {
		t.Fatalf("bad environment: %v", err)
	}
	if _, err := w.SetEndpoint(ctx, publisherID, "live", "ftp://x.example", time.Now()); !errors.Is(err, models.ErrInvalidURL) {
		t.Fatalf("bad url: %v", err)
	}
	if _, err := w.SetEndpoint(ctx, "pub_missing", "live", "https://x.invalid", time.Now()); !errors.Is(err, models.ErrPublisherNotFound) {
		t.Fatalf("unknown publisher: %v", err)
	}
	first, err := w.SetEndpoint(ctx, publisherID, "live", "https://old.invalid/hook", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	second, err := w.SetEndpoint(ctx, publisherID, "live", "https://new.invalid/hook", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if first.Secret == second.Secret || second.Secret != rules.EndpointSecret(testSigningKey, second.Endpoint.ID) {
		t.Fatal("a new endpoint must get its own derived secret")
	}
	var active int
	var activeURL string
	if err := pool.QueryRow(ctx, `SELECT count(*), max(url) FROM webhook_endpoints WHERE publisher_id = $1 AND environment = 'live' AND retired_at IS NULL`, publisherID).Scan(&active, &activeURL); err != nil {
		t.Fatal(err)
	}
	if active != 1 || activeURL != "https://new.invalid/hook" {
		t.Fatalf("active endpoints %d (%s), want only the new one", active, activeURL)
	}
	if _, err := w.SetEndpoint(ctx, publisherID, "sandbox", "https://sandbox.invalid/hook", time.Now()); err != nil {
		t.Fatalf("sandbox has its own endpoint: %v", err)
	}
}

func TestDeliverSendsSignedEventsOnce(t *testing.T) {
	p := newPartner(t, http.StatusOK)
	w, pool := newTestWebhooks(t, services.NewHTTPSender(true), testSettings())
	ctx := context.Background()
	publisherID := mustPublisher(t, pool)
	endpoint, err := w.SetEndpoint(ctx, publisherID, "live", p.server.URL+"/hooks", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	event := models.NewEvent{PublisherID: publisherID, Environment: "live", Type: models.EventCreditsRedeemed, DedupeKey: "test:" + publisherID, Data: map[string]any{"credits": 5}}
	enqueue(t, pool, w, event)
	enqueue(t, pool, w, event)

	counts, err := w.DeliverDue(ctx, time.Now, 100)
	if err != nil || counts.Delivered < 1 {
		t.Fatalf("counts %+v, %v", counts, err)
	}
	got := p.requests()
	if len(got) != 1 {
		t.Fatalf("partner got %d requests, want the event once", len(got))
	}
	ts, _ := strconv.ParseInt(got[0].header.Get(models.HeaderTimestamp), 10, 64)
	if got[0].header.Get(models.HeaderSignature) != rules.Signature(endpoint.Secret, ts, got[0].body) {
		t.Fatal("signature does not check out with the endpoint's secret")
	}
	var body map[string]any
	if err := json.Unmarshal(got[0].body, &body); err != nil {
		t.Fatal(err)
	}
	if body["type"] != "credits.redeemed" || body["eventId"] != got[0].header.Get(models.HeaderEventID) || body["data"].(map[string]any)["credits"] != float64(5) {
		t.Fatalf("body %v", body)
	}
	rows := publisherEvents(t, pool, publisherID)
	if len(rows) != 1 || rows[0].Status != models.StatusDelivered || rows[0].Attempts != 1 || rows[0].LastStatus == nil || *rows[0].LastStatus != 200 {
		t.Fatalf("outbox %+v", rows)
	}
	if _, err := w.DeliverDue(ctx, time.Now, 100); err != nil || len(p.requests()) != 1 {
		t.Fatalf("a delivered event was sent again: %v", err)
	}
}

func TestRolledBackChangeSendsNothing(t *testing.T) {
	w, pool := newTestWebhooks(t, services.NewHTTPSender(true), testSettings())
	publisherID := mustPublisher(t, pool)
	failure := errors.New("the change failed")
	err := pgx.BeginFunc(context.Background(), pool, func(tx pgx.Tx) error {
		if err := w.Enqueue(context.Background(), tx, models.NewEvent{PublisherID: publisherID, Environment: "live", Type: models.EventCreditsIssued, DedupeKey: "rollback:" + publisherID}, time.Now()); err != nil {
			return err
		}
		return failure
	})
	if !errors.Is(err, failure) || len(publisherEvents(t, pool, publisherID)) != 0 {
		t.Fatalf("%v; outbox should be empty", err)
	}
}

func TestFailedSendsRetryThenGiveUp(t *testing.T) {
	p := newPartner(t, http.StatusInternalServerError)
	w, pool := newTestWebhooks(t, services.NewHTTPSender(true), testSettings())
	ctx := context.Background()
	publisherID := mustPublisher(t, pool)
	if _, err := w.SetEndpoint(ctx, publisherID, "live", p.server.URL, time.Now()); err != nil {
		t.Fatal(err)
	}
	enqueue(t, pool, w, models.NewEvent{PublisherID: publisherID, Environment: "live", Type: models.EventCreditsIssued, DedupeKey: "retry:" + publisherID})

	start := time.Now()
	if _, err := w.DeliverDue(ctx, clock(start), 100); err != nil {
		t.Fatal(err)
	}
	rows := publisherEvents(t, pool, publisherID)
	if rows[0].Status != models.StatusPending || rows[0].Attempts != 1 || *rows[0].LastStatus != 500 {
		t.Fatalf("after one 500: %+v", rows[0])
	}
	if wait := rows[0].NextAttemptAt.Sub(start); wait < 59*time.Second || wait > 61*time.Second {
		t.Fatalf("next attempt in %v, want a minute", wait)
	}
	if _, err := w.DeliverDue(ctx, clock(start.Add(30*time.Second)), 100); err != nil || len(p.requests()) != 1 {
		t.Fatalf("an event was sent before its retry time: %v", err)
	}
	if _, err := w.DeliverDue(ctx, clock(start.Add(2*time.Minute)), 100); err != nil {
		t.Fatal(err)
	}
	if _, err := w.DeliverDue(ctx, clock(start.Add(10*time.Minute)), 100); err != nil {
		t.Fatal(err)
	}
	rows = publisherEvents(t, pool, publisherID)
	if rows[0].Status != models.StatusFailed || rows[0].Attempts != 3 || len(p.requests()) != 3 {
		t.Fatalf("after three 500s: %+v and %d requests, want failed after 3", rows[0], len(p.requests()))
	}
}

// downSender is a partner that never answers.
type downSender struct{}

func (downSender) Send(context.Context, models.Outgoing) (int, error) {
	return 0, errors.New("connection refused")
}

func TestUnreachablePartnerIsRetried(t *testing.T) {
	w, pool := newTestWebhooks(t, downSender{}, testSettings())
	ctx := context.Background()
	publisherID := mustPublisher(t, pool)
	if _, err := w.SetEndpoint(ctx, publisherID, "live", "https://down.invalid", time.Now()); err != nil {
		t.Fatal(err)
	}
	enqueue(t, pool, w, models.NewEvent{PublisherID: publisherID, Environment: "live", Type: models.EventCreditsIssued, DedupeKey: "down:" + publisherID})
	if _, err := w.DeliverDue(ctx, time.Now, 100); err != nil {
		t.Fatal(err)
	}
	var lastError string
	if err := pool.QueryRow(ctx, `SELECT last_error FROM webhook_events WHERE publisher_id = $1`, publisherID).Scan(&lastError); err != nil {
		t.Fatal(err)
	}
	rows := publisherEvents(t, pool, publisherID)
	if rows[0].Status != models.StatusPending || rows[0].Attempts != 1 || rows[0].LastStatus != nil || lastError != "connection refused" {
		t.Fatalf("got %+v %q", rows[0], lastError)
	}
}

func TestEventsWithoutAnEndpointAreSkipped(t *testing.T) {
	w, pool := newTestWebhooks(t, downSender{}, testSettings())
	publisherID := mustPublisher(t, pool)
	enqueue(t, pool, w, models.NewEvent{PublisherID: publisherID, Environment: "sandbox", Type: models.EventCreditsIssued, DedupeKey: "skip:" + publisherID})
	if _, err := w.DeliverDue(context.Background(), time.Now, 100); err != nil {
		t.Fatal(err)
	}
	if rows := publisherEvents(t, pool, publisherID); rows[0].Status != models.StatusSkipped || rows[0].Attempts != 0 {
		t.Fatalf("got %+v", rows[0])
	}
}

func TestPendingEventsGoToTheNewEndpoint(t *testing.T) {
	old, current := newPartner(t, http.StatusOK), newPartner(t, http.StatusOK)
	w, pool := newTestWebhooks(t, services.NewHTTPSender(true), testSettings())
	ctx := context.Background()
	publisherID := mustPublisher(t, pool)
	if _, err := w.SetEndpoint(ctx, publisherID, "live", old.server.URL, time.Now()); err != nil {
		t.Fatal(err)
	}
	enqueue(t, pool, w, models.NewEvent{PublisherID: publisherID, Environment: "live", Type: models.EventCreditsIssued, DedupeKey: "moved:" + publisherID})
	if _, err := w.SetEndpoint(ctx, publisherID, "live", current.server.URL, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := w.DeliverDue(ctx, time.Now, 100); err != nil {
		t.Fatal(err)
	}
	if len(old.requests()) != 0 || len(current.requests()) != 1 {
		t.Fatalf("old got %d, new got %d; want only the new endpoint", len(old.requests()), len(current.requests()))
	}
}
