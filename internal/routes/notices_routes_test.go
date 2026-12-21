package routes_test

import (
	"net/http"
	"testing"
)

func TestDashboardUsersAreNotifiedAndSeeTheirAnnouncements(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustEarn(10)
	tokens := s.mustDashboardTokens(targets)

	empty := s.do(http.MethodGet, "/v1/dashboard/notifications", tokens.otherPublisher, "")
	if empty.Status != http.StatusOK || len(itemsOf(t, empty)) != 0 || empty.Body["unreadCount"] != 0.0 {
		t.Fatalf("a quiet publisher's notifications: %d %v", empty.Status, empty.Body)
	}

	if paid := s.payOut(targets.publisherID, "UTR-ntf", "1"); paid.Status != http.StatusCreated {
		t.Fatalf("pay out: %d %v", paid.Status, paid.Body)
	}
	s.payOut(targets.publisherID, "UTR-ntf", "1")
	campaignID := s.queryString(`SELECT id FROM campaigns WHERE brand_id = $1 AND status = 'active' LIMIT 1`, targets.brandID)
	if paused := s.do(http.MethodPost, "/v1/admin/campaigns/"+campaignID+"/pause", testAdminToken, ""); paused.Status != http.StatusOK {
		t.Fatalf("pause campaign: %d %v", paused.Status, paused.Body)
	}

	listed := s.do(http.MethodGet, "/v1/dashboard/notifications", tokens.publisher, "")
	items := itemsOf(t, listed)
	if listed.Status != http.StatusOK || len(items) != 2 || listed.Body["unreadCount"] != 2.0 {
		t.Fatalf("notifications: %d %v", listed.Status, listed.Body)
	}
	if items[0]["kind"] != "campaign_stopped" || items[0]["title"] != "Mango Fizz paused a campaign" || items[0]["link"] != "/publisher/campaigns?phase=paused" {
		t.Errorf("campaign notification: %v", items[0])
	}
	if items[1]["kind"] != "payout_recorded" || items[1]["link"] != "/publisher/earnings?tab=payouts" {
		t.Errorf("payout notification: %v", items[1])
	}
	if others := itemsOf(t, s.do(http.MethodGet, "/v1/dashboard/notifications", tokens.otherPublisher, "")); len(others) != 0 {
		t.Fatalf("another publisher sees %v", others)
	}
	if read := s.do(http.MethodPost, "/v1/dashboard/notifications/read", tokens.publisher, ""); read.Status != http.StatusOK || read.Body["unreadCount"] != 0.0 {
		t.Fatalf("mark read: %d %v", read.Status, read.Body)
	}
	if after := s.do(http.MethodGet, "/v1/dashboard/notifications", tokens.publisher, ""); after.Body["unreadCount"] != 0.0 || len(itemsOf(t, after)) != 2 {
		t.Fatalf("after marking read: %v", after.Body)
	}

	posted := s.do(http.MethodPost, "/v1/admin/announcements", testAdminToken, `{"audience":"publishers","title":"Payouts move to Mondays","body":"From January, payouts go out on Mondays."}`)
	if posted.Status != http.StatusCreated || posted.Body["audience"] != "publishers" {
		t.Fatalf("post announcement: %d %v", posted.Status, posted.Body)
	}
	announcementID := posted.Body["announcementId"]
	seen := false
	for _, a := range itemsOf(t, s.do(http.MethodGet, "/v1/dashboard/announcements?limit=100", tokens.publisher, "")) {
		seen = seen || a["announcementId"] == announcementID
	}
	if !seen {
		t.Fatal("a publisher does not see a publishers' announcement")
	}
	for _, a := range itemsOf(t, s.do(http.MethodGet, "/v1/dashboard/announcements?limit=100", tokens.brand, "")) {
		if a["announcementId"] == announcementID {
			t.Fatal("a brand sees a publishers' announcement")
		}
	}
	wantError(t, s.do(http.MethodPost, "/v1/admin/announcements", testAdminToken, `{"audience":"users","title":"T","body":"B"}`), http.StatusBadRequest, "INVALID_REQUEST")
	for _, token := range []string{tokens.publisher, tokens.brand} {
		wantError(t, s.do(http.MethodPost, "/v1/admin/announcements", token, `{"audience":"everyone","title":"T","body":"B"}`), http.StatusForbidden, "FORBIDDEN")
	}
	wantError(t, s.do(http.MethodGet, "/v1/dashboard/notifications?cursor=nope", tokens.publisher, ""), http.StatusBadRequest, "INVALID_REQUEST")
}
