package routes_test

import (
	"net/http"
	"testing"
	"time"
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

func TestPublisherReportsFollowARealEarningGig(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustEarn(10)
	tokens := s.mustDashboardTokens(targets)
	today := time.Now().UTC().Format("2006-01-02")
	window := "?from=" + today + "&to=" + today

	delivery := s.do(http.MethodGet, "/v1/dashboard/reports/delivery"+window, tokens.publisher, "")
	if totals := delivery.Body["totals"].(map[string]any); delivery.Status != http.StatusOK || totals["requests"] != 1.0 || totals["filled"] != 1.0 || totals["served"] != 1.0 {
		t.Fatalf("delivery: %d %v", delivery.Status, delivery.Body)
	}

	audience := s.do(http.MethodGet, "/v1/dashboard/reports/audience"+window, tokens.publisher, "")
	if totals := audience.Body["totals"].(map[string]any); audience.Status != http.StatusOK || totals["usersReached"] != 1.0 || totals["usersVerified"] != 1.0 || totals["repeatUsers"] != 0.0 {
		t.Fatalf("audience: %d %v", audience.Status, audience.Body)
	}

	payable := s.do(http.MethodGet, "/v1/dashboard/earnings", tokens.publisher, "")
	share := payable.Body["revenueSharePaise"].(float64)
	earnings := s.do(http.MethodGet, "/v1/dashboard/reports/earnings"+window, tokens.publisher, "")
	totals := earnings.Body["totals"].(map[string]any)
	if earnings.Status != http.StatusOK || share <= 0 || totals["earnedPaise"] != share || totals["verified"] != 1.0 || totals["earnedPerVerifiedPaise"] != share {
		t.Fatalf("earnings: %d %v against the publisher's share of %v", earnings.Status, earnings.Body, share)
	}

	engagements := itemsOf(t, s.do(http.MethodGet, "/v1/dashboard/engagements", tokens.publisher, ""))
	if len(engagements) != 1 || engagements[0]["status"] != "verified" || engagements[0]["earnedPaise"] != share || engagements[0]["rejectionReason"] != nil {
		t.Fatalf("engagements: %v", engagements)
	}
	reserved := s.reserve(targets.secret, "user-42", "order-portal", "1")
	if reserved.Status != http.StatusCreated {
		t.Fatalf("reserve: %d %v", reserved.Status, reserved.Body)
	}
	if res := s.do(http.MethodPost, "/v1/redemptions/"+reserved.Body["redemptionId"].(string)+"/cancel", targets.secret, ""); res.Status != http.StatusOK {
		t.Fatalf("cancel: %d %v", res.Status, res.Body)
	}
	redemptions := itemsOf(t, s.do(http.MethodGet, "/v1/dashboard/redemptions?status=cancelled", tokens.publisher, ""))
	if len(redemptions) != 1 || redemptions[0]["orderRef"] != "order-portal" || redemptions[0]["amountCredits"] != 1.0 || redemptions[0]["decidedAt"] == nil {
		t.Fatalf("redemptions: %v", redemptions)
	}

	if res := s.reverseEngagement(engagements[0]["engagementId"].(string), "fraud"); res.Status != http.StatusOK {
		t.Fatalf("reverse: %d %v", res.Status, res.Body)
	}
	reversed := itemsOf(t, s.do(http.MethodGet, "/v1/dashboard/engagements?status=reversed", tokens.publisher, ""))
	if len(reversed) != 1 || reversed[0]["reversalReason"] != "fraud" || reversed[0]["earnedPaise"] != share {
		t.Fatalf("reversed engagements: %v", reversed)
	}
	after := s.do(http.MethodGet, "/v1/dashboard/reports/earnings"+window, tokens.publisher, "").Body["totals"].(map[string]any)
	if after["earnedPaise"] != 0.0 || after["reversedPaise"] != share || after["reversed"] != 1.0 {
		t.Fatalf("earnings after the reversal: %v", after)
	}

	for _, path := range []string{"/v1/dashboard/reports/delivery" + window, "/v1/dashboard/reports/audience" + window, "/v1/dashboard/reports/earnings" + window, "/v1/dashboard/engagements", "/v1/dashboard/redemptions"} {
		for _, token := range []string{tokens.brand, testAdminToken} {
			wantError(t, s.do(http.MethodGet, path, token, ""), http.StatusForbidden, "FORBIDDEN")
		}
	}
	for _, path := range []string{"/v1/dashboard/engagements", "/v1/dashboard/redemptions"} {
		if other := itemsOf(t, s.do(http.MethodGet, path, tokens.otherPublisher, "")); len(other) != 0 {
			t.Fatalf("another publisher sees %s: %v", path, other)
		}
	}
	wantError(t, s.do(http.MethodGet, "/v1/dashboard/engagements?status=pending", tokens.publisher, ""), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.do(http.MethodGet, "/v1/dashboard/redemptions?limit=0", tokens.publisher, ""), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.do(http.MethodGet, "/v1/dashboard/reports/delivery?from=today&to="+today, tokens.publisher, ""), http.StatusBadRequest, "INVALID_REQUEST")
}
