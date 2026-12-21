package routes_test

import (
	"net/http"
	"strings"
	"testing"
)

// itemsOf returns a list response's items.
func itemsOf(t *testing.T, res testResponse) []map[string]any {
	t.Helper()
	raw, ok := res.Body["items"].([]any)
	if !ok {
		t.Fatalf("no items in %d %v", res.Status, res.Body)
	}
	items := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		items = append(items, item.(map[string]any))
	}
	return items
}

func TestDashboardPayoutsAreThePublishersOwnNewestFirst(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustEarn(10)
	tokens := s.mustDashboardTokens(targets)
	for _, ref := range []string{"UTR-1", "UTR-2"} {
		if res := s.payOut(targets.publisherID, ref, "100"); res.Status != http.StatusCreated {
			t.Fatalf("pay out %s: %d %v", ref, res.Status, res.Body)
		}
	}

	first := s.do(http.MethodGet, "/v1/dashboard/payouts?limit=1", tokens.publisher, "")
	items := itemsOf(t, first)
	if first.Status != http.StatusOK || len(items) != 1 || items[0]["payoutRef"] != "UTR-2" || items[0]["amountPaise"] != 100.0 {
		t.Fatalf("first page: %d %v", first.Status, first.Body)
	}
	cursor, _ := first.Body["nextCursor"].(string)
	second := s.do(http.MethodGet, "/v1/dashboard/payouts?limit=1&cursor="+cursor, tokens.publisher, "")
	if items := itemsOf(t, second); len(items) != 1 || items[0]["payoutRef"] != "UTR-1" || second.Body["nextCursor"] != nil {
		t.Fatalf("second page: %d %v", second.Status, second.Body)
	}
	if other := s.do(http.MethodGet, "/v1/dashboard/payouts", tokens.otherPublisher, ""); len(itemsOf(t, other)) != 0 {
		t.Fatalf("another publisher sees %v", other.Body)
	}
	wantError(t, s.do(http.MethodGet, "/v1/dashboard/payouts?limit=0", tokens.publisher, ""), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.do(http.MethodGet, "/v1/dashboard/payouts?cursor=nonsense", tokens.publisher, ""), http.StatusBadRequest, "INVALID_REQUEST")
	for _, token := range []string{tokens.brand, testAdminToken} {
		wantError(t, s.do(http.MethodGet, "/v1/dashboard/payouts", token, ""), http.StatusForbidden, "FORBIDDEN")
	}
}

func TestPublisherBlocksAndUnblocksBrandsForItsOwnApps(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	tokens := s.mustDashboardTokens(targets)
	publisherUserID, publisherToken := s.mustDashboardUser(`{"name":"Shoply ops","role":"publisher","publisherId":"` + targets.publisherID + `"}`)
	path := "/v1/dashboard/blocked-brands/" + targets.brandID

	if !s.listedOnSomePageAs("/v1/dashboard/brands", publisherToken, targets.brandID) {
		t.Fatal("the publisher cannot find the brand to block")
	}
	brands := s.do(http.MethodGet, "/v1/dashboard/brands?limit=5", publisherToken, "")
	for _, item := range itemsOf(t, brands) {
		if len(item) != 3 || item["category"] != "other" {
			t.Fatalf("a brand choice should hold only its id, name and category: %v", item)
		}
	}

	blocked := s.do(http.MethodPut, path, publisherToken, "")
	items := itemsOf(t, blocked)
	if blocked.Status != http.StatusOK || len(items) != 1 || items[0]["brandId"] != targets.brandID || items[0]["name"] != "Mango Fizz" {
		t.Fatalf("block: %d %v", blocked.Status, blocked.Body)
	}
	admin := s.do(http.MethodGet, "/v1/admin/publishers/"+targets.publisherID+"/blocked-brands", testAdminToken, "")
	if ids := admin.Body["brandIds"].([]any); len(ids) != 1 || ids[0] != targets.brandID {
		t.Fatalf("the admin should see the same block: %v", admin.Body)
	}
	if other := s.do(http.MethodGet, "/v1/dashboard/blocked-brands", tokens.otherPublisher, ""); len(itemsOf(t, other)) != 0 {
		t.Fatalf("another publisher sees %v", other.Body)
	}
	audit := s.auditOf(publisherUserID)
	if len(audit) != 1 || audit[0]["route"] != "/v1/dashboard/blocked-brands/{brandId}" || audit[0]["method"] != http.MethodPut {
		t.Fatalf("audit: %v", audit)
	}

	wantError(t, s.do(http.MethodPut, "/v1/dashboard/blocked-brands/brd_missing", publisherToken, ""), http.StatusNotFound, "NOT_FOUND")
	unblocked := s.do(http.MethodDelete, path, publisherToken, "")
	if unblocked.Status != http.StatusOK || len(itemsOf(t, unblocked)) != 0 {
		t.Fatalf("unblock: %d %v", unblocked.Status, unblocked.Body)
	}
	for name, token := range map[string]string{"brand": tokens.brand, "super admin": testAdminToken} {
		for _, req := range []struct{ method, path string }{
			{http.MethodGet, "/v1/dashboard/brands"},
			{http.MethodGet, "/v1/dashboard/blocked-brands"},
			{http.MethodPut, path},
			{http.MethodDelete, path},
		} {
			if res := s.do(req.method, req.path, token, ""); res.Status != http.StatusForbidden {
				t.Errorf("%s %s %s: got %d, want 403", name, req.method, req.path, res.Status)
			}
		}
	}
}

func TestPublisherSetsItsOwnWebhookEndpoints(t *testing.T) {
	s := newTestServerWithWebhooks(t)
	targets := s.mustAdTargets()
	tokens := s.mustDashboardTokens(targets)

	if res := s.do(http.MethodGet, "/v1/dashboard/webhook-endpoints", tokens.publisher, ""); res.Status != http.StatusOK || len(itemsOf(t, res)) != 0 {
		t.Fatalf("before any is set: %d %v", res.Status, res.Body)
	}
	set := s.do(http.MethodPut, "/v1/dashboard/webhook-endpoints/live", tokens.publisher, `{"url":"https://hooks.shoply.invalid/mobtale"}`)
	if set.Status != http.StatusOK || set.Body["publisherId"] != targets.publisherID || set.Body["environment"] != "live" {
		t.Fatalf("set: %d %v", set.Status, set.Body)
	}
	if secret, _ := set.Body["signingSecret"].(string); !strings.HasPrefix(secret, "whsec_") || set.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("signing secret %v, Cache-Control %q", set.Body["signingSecret"], set.Header.Get("Cache-Control"))
	}
	listed := s.do(http.MethodGet, "/v1/dashboard/webhook-endpoints", tokens.publisher, "")
	items := itemsOf(t, listed)
	if len(items) != 1 || items[0]["url"] != "https://hooks.shoply.invalid/mobtale" || items[0]["signingSecret"] != nil {
		t.Fatalf("listed: %v", listed.Body)
	}
	if other := s.do(http.MethodGet, "/v1/dashboard/webhook-endpoints", tokens.otherPublisher, ""); len(itemsOf(t, other)) != 0 {
		t.Fatalf("another publisher sees %v", other.Body)
	}

	wantError(t, s.do(http.MethodPut, "/v1/dashboard/webhook-endpoints/staging", tokens.publisher, `{"url":"https://hooks.shoply.invalid"}`), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.do(http.MethodPut, "/v1/dashboard/webhook-endpoints/live", tokens.publisher, `{"url":"ftp://hooks.shoply.invalid"}`), http.StatusBadRequest, "INVALID_REQUEST")
	for name, token := range map[string]string{"brand": tokens.brand, "super admin": testAdminToken} {
		if res := s.do(http.MethodGet, "/v1/dashboard/webhook-endpoints", token, ""); res.Status != http.StatusForbidden {
			t.Errorf("%s list: got %d, want 403", name, res.Status)
		}
		if res := s.do(http.MethodPut, "/v1/dashboard/webhook-endpoints/live", token, `{"url":"https://hooks.shoply.invalid"}`); res.Status != http.StatusForbidden {
			t.Errorf("%s set: got %d, want 403", name, res.Status)
		}
	}
}

func TestPublisherWebhookRoutesAreOffWhenWebhooksAreOff(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	for _, req := range []struct{ method, path string }{
		{http.MethodGet, "/v1/dashboard/webhook-endpoints"},
		{http.MethodPut, "/v1/dashboard/webhook-endpoints/live"},
	} {
		// Unauthenticated on purpose: a served route would answer 401.
		if res := s.doRaw(req.method, req.path, `{"url":"https://hooks.shoply.invalid"}`); res.Code != http.StatusNotFound && res.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s %s with webhooks off: %d", req.method, req.path, res.Code)
		}
	}
}
