package routes_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/config"
)

// testWebhooks turns webhooks on with http:// endpoints allowed.
var testWebhooks = config.Webhooks{
	SigningKey:            "routes-test-webhook-signing-key-0123456789",
	Timeout:               time.Second,
	MaxAttempts:           3,
	RetryBase:             time.Minute,
	RetryMax:              time.Hour,
	Lease:                 time.Minute,
	AllowInsecureURLs:     true,
	AllowPrivateAddresses: true,
}

// outboxTypes lists the event types waiting for that publisher, sorted by
// name (events from one transaction share a time), then marks them skipped so no delivery run in another test sends them.
func (s *testServer) outboxTypes(publisherID string) []string {
	s.t.Helper()
	ctx := context.Background()
	rows, err := s.pool.Query(ctx, `SELECT type FROM webhook_events WHERE publisher_id = $1 ORDER BY type`, publisherID)
	if err != nil {
		s.t.Fatal(err)
	}
	var types []string
	for rows.Next() {
		var typ string
		if err := rows.Scan(&typ); err != nil {
			s.t.Fatal(err)
		}
		types = append(types, typ)
	}
	if err := rows.Err(); err != nil {
		s.t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `UPDATE webhook_events SET status = 'skipped', finished_at = now() WHERE publisher_id = $1 AND status = 'pending'`, publisherID); err != nil {
		s.t.Fatal(err)
	}
	return types
}

func TestAdminSetsAWebhookEndpointForAPublisher(t *testing.T) {
	s := newTestServerWithWebhooks(t)
	publisherID := s.mustCreate("/v1/admin/publishers", `{"name":"Shoply"}`, "publisherId")
	path := "/v1/admin/publishers/" + publisherID + "/webhook-endpoints"

	set := s.do(http.MethodPost, path, testAdminToken, `{"environment":"live","url":"https://hooks.shoply.invalid/mobtale"}`)
	if set.Status != http.StatusCreated || set.Body["publisherId"] != publisherID || set.Body["environment"] != "live" {
		t.Fatalf("set endpoint: %d %v", set.Status, set.Body)
	}
	if secret, _ := set.Body["signingSecret"].(string); !strings.HasPrefix(secret, "whsec_") {
		t.Fatalf("signing secret %v", set.Body["signingSecret"])
	}
	if set.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("Cache-Control %q", set.Header.Get("Cache-Control"))
	}

	wantError(t, s.do(http.MethodPost, path, testAdminToken, `{"environment":"live","url":"ftp://hooks.shoply.invalid"}`), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.do(http.MethodPost, path, testAdminToken, `{"environment":"staging","url":"https://hooks.shoply.invalid"}`), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.do(http.MethodPost, "/v1/admin/publishers/pub_missing/webhook-endpoints", testAdminToken, `{"environment":"live","url":"https://hooks.shoply.invalid"}`), http.StatusNotFound, "NOT_FOUND")
	if res := s.do(http.MethodPost, path, "not-the-admin-token", `{"environment":"live","url":"https://hooks.shoply.invalid"}`); res.Status != http.StatusUnauthorized {
		t.Fatalf("without the admin token: %d %v", res.Status, res.Body)
	}
}

func TestEarningAndSpendingCreditsQueuesWebhooks(t *testing.T) {
	s := newTestServerWithWebhooks(t)
	targets := s.mustEarn(10)
	id := s.reserve(targets.secret, "user-42", "order-1", "4").Body["redemptionId"].(string)
	for i := 0; i < 2; i++ {
		if res := s.do(http.MethodPost, "/v1/redemptions/"+id+"/confirm", targets.secret, ""); res.Status != http.StatusOK {
			t.Fatalf("confirm %d: %d %v", i, res.Status, res.Body)
		}
	}
	got := strings.Join(s.outboxTypes(targets.publisherID), ",")
	if want := "credits.issued,credits.redeemed,engagement.verified"; got != want {
		t.Fatalf("outbox %q, want %q", got, want)
	}
}

func TestWebhookEndpointsCannotBeSetWhenWebhooksAreOff(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	publisherID := s.mustCreate("/v1/admin/publishers", `{"name":"Shoply"}`, "publisherId")
	res := s.doRaw(http.MethodPost, "/v1/admin/publishers/"+publisherID+"/webhook-endpoints", `{"environment":"live","url":"https://hooks.shoply.invalid"}`)
	if res.Code != http.StatusNotFound && res.Code != http.StatusMethodNotAllowed {
		t.Fatalf("with webhooks off: %d", res.Code)
	}
}
