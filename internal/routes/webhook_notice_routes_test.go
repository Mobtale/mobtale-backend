package routes_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// outboxData is the data of the one event of that type waiting for the
// publisher.
func (s *testServer) outboxData(publisherID, eventType string) map[string]any {
	s.t.Helper()
	var body string
	err := s.pool.QueryRow(context.Background(), `SELECT body FROM webhook_events WHERE publisher_id = $1 AND type = $2`, publisherID, eventType).Scan(&body)
	if err != nil {
		s.t.Fatalf("%s for %s: %v", eventType, publisherID, err)
	}
	var event struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &event); err != nil {
		s.t.Fatal(err)
	}
	return event.Data
}

func TestPausingAServingCampaignQueuesCampaignPaused(t *testing.T) {
	s := newTestServerWithWebhooks(t)
	targets := s.mustAdTargets()
	campaignID := s.mustServingCampaign(targets.brandID, targets.placementID, 2000, 10)
	if res := s.do(http.MethodPost, "/v1/admin/campaigns/"+campaignID+"/pause", testAdminToken, ""); res.Status != http.StatusOK {
		t.Fatalf("pause: %d %v", res.Status, res.Body)
	}
	data := s.outboxData(targets.publisherID, "campaign.paused")
	placements, _ := data["placementIds"].([]any)
	if data["campaignId"] != campaignID || data["brandId"] != targets.brandID || data["status"] != "paused" || len(placements) != 1 || placements[0] != targets.placementID {
		t.Fatalf("campaign.paused data %v", data)
	}
	// One for sandbox and one for live, since a campaign serves in both.
	if got := strings.Join(s.outboxTypes(targets.publisherID), ","); got != "campaign.paused,campaign.paused" {
		t.Fatalf("outbox %q", got)
	}
}

func TestAnOldSDKQueuesOneDeprecationNotice(t *testing.T) {
	s := newTestServerWithWebhooks(t)
	targets := s.mustAdTargets()
	for i := 0; i < 2; i++ {
		if res := s.partnerConfig(targets.sessionToken, sdkHeaders); res.Status != http.StatusOK {
			t.Fatalf("config %d: %d %v", i, res.Status, res.Body)
		}
	}
	data := s.outboxData(targets.publisherID, "sdk.deprecated")
	if data["appId"] != targets.appID || data["sdkVersion"] != "1.0.0" || data["deprecatedBelow"] != "1.1.0" || data["minSdkVersion"] != "1.0.0" || data["platform"] == "" {
		t.Fatalf("sdk.deprecated data %v", data)
	}
	if got := strings.Join(s.outboxTypes(targets.publisherID), ","); got != "sdk.deprecated" {
		t.Fatalf("outbox %q, want one notice", got)
	}
	if got := s.queryString(`SELECT count(*)::text FROM notifications WHERE owner_id = $1 AND kind = 'sdk_outdated'`, targets.publisherID); got != "1" {
		t.Fatalf("%s dashboard notifications, want one", got)
	}
}

func TestWebhookEndpointsMustBePublic(t *testing.T) {
	s := newTestServerWithStrictWebhooks(t)
	publisherID := s.mustCreate("/v1/admin/publishers", `{"name":"Shoply"}`, "publisherId")
	path := "/v1/admin/publishers/" + publisherID + "/webhook-endpoints"
	for _, url := range []string{"https://10.0.0.1/hook", "https://127.0.0.1/hook", "https://169.254.169.254/latest", "https://localhost/hook", "https://intranet/hook"} {
		wantError(t, s.do(http.MethodPost, path, testAdminToken, `{"environment":"live","url":"`+url+`"}`), http.StatusBadRequest, "INVALID_REQUEST")
	}
	if res := s.do(http.MethodPost, path, testAdminToken, `{"environment":"live","url":"https://hooks.shoply.example/mobtale"}`); res.Status != http.StatusCreated {
		t.Fatalf("public endpoint: %d %v", res.Status, res.Body)
	}
}

func TestPartnerSetsItsOwnWebhookEndpoint(t *testing.T) {
	s := newTestServerWithWebhooks(t)
	targets := s.mustAdTargets()
	const path = "/v1/partner/webhook-endpoint"
	wantError(t, s.do(http.MethodGet, path, targets.secret, ""), http.StatusNotFound, "NOT_FOUND")

	set := s.do(http.MethodPut, path, targets.secret, `{"url":"https://hooks.shoply.example/mobtale"}`)
	if set.Status != http.StatusOK || set.Body["publisherId"] != targets.publisherID || set.Body["environment"] != "live" {
		t.Fatalf("set endpoint: %d %v", set.Status, set.Body)
	}
	if secret, _ := set.Body["signingSecret"].(string); !strings.HasPrefix(secret, "whsec_") || set.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("secret %v, Cache-Control %q", set.Body["signingSecret"], set.Header.Get("Cache-Control"))
	}

	got := s.do(http.MethodGet, path, targets.secret, "")
	if got.Status != http.StatusOK || got.Body["endpointId"] != set.Body["endpointId"] || got.Body["url"] != "https://hooks.shoply.example/mobtale" {
		t.Fatalf("get endpoint: %d %v", got.Status, got.Body)
	}
	if _, shown := got.Body["signingSecret"]; shown {
		t.Fatal("reading the endpoint showed its signing secret")
	}

	wantError(t, s.do(http.MethodPut, path, targets.secret, `{"url":"ftp://hooks.shoply.example"}`), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.do(http.MethodPut, path, "not-a-secret", `{"url":"https://hooks.shoply.example"}`), http.StatusUnauthorized, "INVALID_API_SECRET")
	if res := s.do(http.MethodGet, path, targets.sessionToken, ""); res.Status != http.StatusUnauthorized {
		t.Fatalf("with a session token: %d %v", res.Status, res.Body)
	}
}

func TestPartnerWebhookEndpointIsOffWithoutWebhooks(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	res := s.doRaw(http.MethodGet, "/v1/partner/webhook-endpoint", "")
	if res.Code != http.StatusNotFound && res.Code != http.StatusMethodNotAllowed {
		t.Fatalf("with webhooks off: %d", res.Code)
	}
}
