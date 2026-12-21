package routes_test

import (
	"net/http"
	"testing"
)

func TestPublisherSeesItsOwnAppsCampaignsAndIntegration(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustEarn(10)
	tokens := s.mustDashboardTokens(targets)

	apps := itemsOf(t, s.do(http.MethodGet, "/v1/dashboard/apps", tokens.publisher, ""))
	if len(apps) != 2 || apps[0]["appId"] != targets.appID || apps[0]["name"] != "Shoply Android" {
		t.Fatalf("apps: %v", apps)
	}
	placements := apps[0]["placements"].([]any)
	if len(placements) != 1 || placements[0].(map[string]any)["placementId"] != targets.placementID {
		t.Fatalf("placements of the first app: %v", placements)
	}
	if other := itemsOf(t, s.do(http.MethodGet, "/v1/dashboard/apps", tokens.otherPublisher, "")); len(other) != 0 {
		t.Fatalf("another publisher sees %v", other)
	}

	campaigns := s.do(http.MethodGet, "/v1/dashboard/publisher-campaigns?phase=running", tokens.publisher, "")
	items := itemsOf(t, campaigns)
	if campaigns.Status != http.StatusOK || len(items) != 1 || items[0]["brandName"] != "Mango Fizz" || items[0]["phase"] != "running" {
		t.Fatalf("campaigns: %d %v", campaigns.Status, campaigns.Body)
	}
	for _, money := range []string{"pricePaise", "budgetPaise", "spentTodayPaise", "dailyBudgetPaise"} {
		if _, shown := items[0][money]; shown {
			t.Errorf("a publisher sees the brand's %s: %v", money, items[0])
		}
	}
	if other := itemsOf(t, s.do(http.MethodGet, "/v1/dashboard/publisher-campaigns", tokens.otherPublisher, "")); len(other) != 0 {
		t.Fatalf("another publisher sees %v", other)
	}
	wantError(t, s.do(http.MethodGet, "/v1/dashboard/publisher-campaigns?phase=draft", tokens.publisher, ""), http.StatusBadRequest, "INVALID_REQUEST")

	sent := s.sendEvents(targets.sessionToken, `{"events":[{"eventId":"e-1","sequence":1,"name":"sdk_initialized","occurredAt":"2026-12-17T12:00:00Z"}]}`)
	if sent.Status != http.StatusAccepted {
		t.Fatalf("events: %d %v", sent.Status, sent.Body)
	}
	integration := s.do(http.MethodGet, "/v1/dashboard/integration", tokens.publisher, "")
	statuses := itemsOf(t, integration)
	if integration.Body["recentWindowSeconds"] == nil || len(statuses) != 1 || statuses[0]["appId"] != targets.appID ||
		statuses[0]["sdkVersion"] != "1.0.0" || statuses[0]["platform"] != "android" || statuses[0]["recentEvents"] != 1.0 {
		t.Fatalf("integration: %d %v", integration.Status, integration.Body)
	}

	for _, path := range []string{"/v1/dashboard/apps", "/v1/dashboard/publisher-campaigns", "/v1/dashboard/integration"} {
		for _, token := range []string{tokens.brand, testAdminToken} {
			wantError(t, s.do(http.MethodGet, path, token, ""), http.StatusForbidden, "FORBIDDEN")
		}
	}
}
