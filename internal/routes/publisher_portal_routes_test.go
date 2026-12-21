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
	if totals := audience.Body["totals"].(map[string]any); audience.Status != http.StatusOK || totals["usersReached"] != 1.0 || totals["usersVerified"] != 1.0 || totals["repeatUsers"] != 0.0 || totals["activeUsers"] != 1.0 {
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

func TestPartnerOrderTotalsReachTheCommerceReport(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustEarn(10)
	tokens := s.mustDashboardTokens(targets)
	today := time.Now().UTC().Format("2006-01-02")
	window := "?from=" + today + "&to=" + today

	bought := s.reserve(targets.secret, "user-42", "order-bought", "2")
	if bought.Status != http.StatusCreated {
		t.Fatalf("reserve: %d %v", bought.Status, bought.Body)
	}
	boughtID := bought.Body["redemptionId"].(string)
	wantError(t, s.do(http.MethodPost, "/v1/redemptions/"+boughtID+"/confirm", targets.secret, `{"orderTotalPaise":0}`), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.do(http.MethodPost, "/v1/redemptions/"+boughtID+"/confirm", targets.secret, `{"orderTotalPaise":"5000"}`), http.StatusBadRequest, "INVALID_REQUEST")
	for i, body := range []string{`{"orderTotalPaise":250000}`, `{"orderTotalPaise":999}`, ""} {
		confirmed := s.do(http.MethodPost, "/v1/redemptions/"+boughtID+"/confirm", targets.secret, body)
		if confirmed.Status != http.StatusOK || confirmed.Body["status"] != "confirmed" || confirmed.Body["orderTotalPaise"] != 250000.0 {
			t.Fatalf("confirm %d: %d %v", i, confirmed.Status, confirmed.Body)
		}
	}
	listed := itemsOf(t, s.do(http.MethodGet, "/v1/dashboard/redemptions?status=confirmed", tokens.publisher, ""))
	if len(listed) != 1 || listed[0]["orderTotalPaise"] != 250000.0 {
		t.Fatalf("confirmed redemptions: %v", listed)
	}
	commerce := s.do(http.MethodGet, "/v1/dashboard/reports/commerce"+window, tokens.publisher, "")
	sales := commerce.Body["totals"].(map[string]any)
	if commerce.Status != http.StatusOK || sales["confirmedRedemptions"] != 1.0 || sales["ordersWithTotal"] != 1.0 || sales["orderTotalPaise"] != 250000.0 ||
		sales["redeemedPaise"] != 200.0 || sales["averageOrderPaise"] != 250000.0 || sales["creditShareBasisPoints"] != 8.0 || len(commerce.Body["days"].([]any)) != 1 {
		t.Fatalf("commerce: %d %v", commerce.Status, commerce.Body)
	}
	if other := s.do(http.MethodGet, "/v1/dashboard/reports/commerce"+window, tokens.otherPublisher, ""); other.Body["totals"].(map[string]any)["confirmedRedemptions"] != 0.0 {
		t.Fatalf("another publisher sees %v", other.Body)
	}

	for _, token := range []string{tokens.brand, testAdminToken} {
		wantError(t, s.do(http.MethodGet, "/v1/dashboard/reports/commerce"+window, token, ""), http.StatusForbidden, "FORBIDDEN")
	}
}

func TestPublisherBlocksACategoryAndItsBrandsStopServing(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	tokens := s.mustDashboardTokens(targets)
	s.mustServingCampaign(targets.brandID, targets.placementID, 1000, 4)

	moved := s.do(http.MethodPut, "/v1/admin/brands/"+targets.brandID+"/category", testAdminToken, `{"category":"gaming"}`)
	if moved.Status != http.StatusOK || moved.Body["category"] != "gaming" {
		t.Fatalf("set category: %d %v", moved.Status, moved.Body)
	}
	listed := s.do(http.MethodGet, "/v1/dashboard/blocked-categories", tokens.publisher, "")
	if categories := listed.Body["categories"].([]any); len(categories) != 11 || len(itemsOf(t, listed)) != 0 {
		t.Fatalf("categories: %d %v", listed.Status, listed.Body)
	}
	blocked := s.do(http.MethodPut, "/v1/dashboard/blocked-categories/gaming", tokens.publisher, "")
	if items := itemsOf(t, blocked); blocked.Status != http.StatusOK || len(items) != 1 || items[0]["category"] != "gaming" {
		t.Fatalf("block: %d %v", blocked.Status, blocked.Body)
	}
	ad := s.adRequest(targets.sessionToken, `{"placementId":"`+targets.placementID+`"}`)
	if gigs, _ := ad.Body["gigs"].([]any); ad.Status != http.StatusOK || len(gigs) != 0 {
		t.Fatalf("a blocked category's gig still served: %d %v", ad.Status, ad.Body)
	}
	if res := s.do(http.MethodDelete, "/v1/dashboard/blocked-categories/gaming", tokens.publisher, ""); len(itemsOf(t, res)) != 0 {
		t.Fatalf("unblock: %d %v", res.Status, res.Body)
	}
	again := s.adRequest(targets.sessionToken, `{"placementId":"`+targets.placementID+`"}`)
	if gigs, _ := again.Body["gigs"].([]any); len(gigs) != 1 {
		t.Fatalf("unblocked category still kept out: %d %v", again.Status, again.Body)
	}

	wantError(t, s.do(http.MethodPut, "/v1/dashboard/blocked-categories/betting", tokens.publisher, ""), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.do(http.MethodPut, "/v1/admin/brands/"+targets.brandID+"/category", testAdminToken, `{"category":"betting"}`), http.StatusBadRequest, "INVALID_REQUEST")
	for _, token := range []string{tokens.brand, testAdminToken} {
		wantError(t, s.do(http.MethodGet, "/v1/dashboard/blocked-categories", token, ""), http.StatusForbidden, "FORBIDDEN")
	}
	if other := itemsOf(t, s.do(http.MethodGet, "/v1/dashboard/blocked-categories", tokens.otherPublisher, "")); len(other) != 0 {
		t.Fatalf("another publisher sees %v", other)
	}
}
