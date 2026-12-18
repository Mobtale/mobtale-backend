package routes_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/sdkclient"
	sessionmodels "github.com/Mobtale/mobtale-backend/internal/session/models"
)

var sdkHeaders = map[string]string{
	sdkclient.HeaderVersion:  "1.0.0",
	sdkclient.HeaderPlatform: "android",
	sdkclient.HeaderDeviceID: "device-1",
}

type adTargets struct {
	brandID          string
	publisherID      string
	placementID      string
	otherPlacementID string
	appID            string
	secret           string
	sessionToken     string
}

// mustAdTargets sets up a brand, an app with a Video Poll placement and a
// live SDK session for it, and a placement in another app.
func (s *testServer) mustAdTargets() adTargets {
	s.t.Helper()
	brandID := s.mustCreate("/v1/admin/brands", `{"name":"Mango Fizz"}`, "brandId")
	publisherID := s.mustCreate("/v1/admin/publishers", `{"name":"Shoply"}`, "publisherId")
	appID := s.mustCreate("/v1/admin/publishers/"+publisherID+"/apps", `{"name":"Shoply Android","platform":"android"}`, "appId")
	otherAppID := s.mustCreate("/v1/admin/publishers/"+publisherID+"/apps", `{"name":"Shoply iOS","platform":"ios"}`, "appId")
	targets := adTargets{
		brandID:          brandID,
		publisherID:      publisherID,
		placementID:      s.mustCreate("/v1/admin/apps/"+appID+"/placements", `{"name":"Earn tab","gigTypes":["video_poll"]}`, "placementId"),
		otherPlacementID: s.mustCreate("/v1/admin/apps/"+otherAppID+"/placements", `{"name":"Earn tab","gigTypes":["video_poll"]}`, "placementId"),
		appID:            appID,
	}
	issued := s.do(http.MethodPost, "/v1/admin/apps/"+appID+"/api-credentials", testAdminToken, `{"environment":"live"}`)
	if issued.Status != http.StatusCreated {
		s.t.Fatalf("issue secret: %d %v", issued.Status, issued.Body)
	}
	targets.secret = issued.Body["secret"].(string)
	session := s.do(http.MethodPost, "/v1/sdk/sessions", targets.secret, `{"partnerUserRef":"user-42"}`)
	if session.Status != http.StatusCreated {
		s.t.Fatalf("session: %d %v", session.Status, session.Body)
	}
	targets.sessionToken = session.Body["sessionToken"].(string)
	return targets
}

func (s *testServer) mustServingCampaign(brandID, placementID string, pricePaise, rewardCredits int) string {
	s.t.Helper()
	id := s.mustCreate("/v1/admin/campaigns", campaignBody(brandID, placementID, pricePaise, rewardCredits), "campaignId")
	base := "/v1/admin/campaigns/" + id
	if res := s.do(http.MethodPost, base+"/fund", testAdminToken, `{"amountPaise":50000,"idempotencyKey":"fund-1"}`); res.Status != http.StatusOK {
		s.t.Fatalf("fund: %d %v", res.Status, res.Body)
	}
	if res := s.do(http.MethodPost, base+"/approve", testAdminToken, ""); res.Status != http.StatusOK {
		s.t.Fatalf("approve: %d %v", res.Status, res.Body)
	}
	return id
}

func (s *testServer) adRequest(sessionToken, rawBody string) testResponse {
	s.t.Helper()
	return s.doWithHeaders(http.MethodPost, "/v1/ad-requests", sessionToken, rawBody, sdkHeaders)
}

func TestAdRequestReturnsSignedGigsBestFirst(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	cheaper := s.mustServingCampaign(targets.brandID, targets.placementID, 1000, 4)
	dearer := s.mustServingCampaign(targets.brandID, targets.placementID, 2000, 9)
	s.mustServingCampaign(targets.brandID, targets.otherPlacementID, 5000, 20)

	res := s.adRequest(targets.sessionToken, `{"placementId":"`+targets.placementID+`"}`)
	if res.Status != http.StatusOK || res.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("ad request: %d %v %v", res.Status, res.Header, res.Body)
	}
	gigs := res.Body["gigs"].([]any)
	if len(gigs) != 2 || res.Body["emptyReason"] != nil {
		t.Fatalf("want the two campaigns on this placement, got %v", res.Body)
	}
	first := gigs[0].(map[string]any)
	if first["rewardCredits"] != float64(9) || first["brand"].(map[string]any)["name"] != "Mango Fizz" || first["estimatedDurationSeconds"] != float64(15) {
		t.Fatalf("first gig %v, want the Rs 20 campaign", first)
	}
	if gigs[1].(map[string]any)["rewardCredits"] != float64(4) {
		t.Fatalf("second gig %v, want the Rs 10 campaign", gigs[1])
	}
	deliveryID := first["deliveryId"].(string)
	if !strings.HasPrefix(deliveryID, "dlv_") || strings.Contains(deliveryID, "user-42") || strings.Contains(deliveryID, dearer) || strings.Contains(deliveryID, cheaper) {
		t.Fatalf("deliveryId %q should be an opaque signed id", deliveryID)
	}
	expires, err := time.Parse(time.RFC3339, first["deliveryExpiresAt"].(string))
	if err != nil || time.Until(expires) < 29*time.Minute || time.Until(expires) > 31*time.Minute {
		t.Fatalf("deliveryExpiresAt %v, %v; want about 30 minutes from now", first["deliveryExpiresAt"], err)
	}

	one := s.adRequest(targets.sessionToken, `{"placementId":"`+targets.placementID+`","maxGigs":1}`)
	if one.Status != http.StatusOK || len(one.Body["gigs"].([]any)) != 1 {
		t.Fatalf("maxGigs 1: %d %v", one.Status, one.Body)
	}
}

func TestAdRequestWithNothingToShowSaysWhenToRetry(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	res := s.adRequest(targets.sessionToken, `{"placementId":"`+targets.placementID+`"}`)
	if res.Status != http.StatusOK || len(res.Body["gigs"].([]any)) != 0 || res.Body["emptyReason"] != "NO_GIGS" {
		t.Fatalf("got %d %v, want an empty list with NO_GIGS", res.Status, res.Body)
	}
	retryAt, err := time.Parse(time.RFC3339, res.Body["retryAt"].(string))
	if err != nil || time.Until(retryAt) < 29*time.Minute || time.Until(retryAt) > 31*time.Minute {
		t.Fatalf("retryAt %v, %v; want about 30 minutes from now", res.Body["retryAt"], err)
	}
}

func TestAdRequestRejectsBadInputWithContractErrors(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	cases := []struct {
		name, token, body, code string
		status                  int
	}{
		{"no session", "", `{"placementId":"` + targets.placementID + `"}`, "SESSION_EXPIRED", http.StatusUnauthorized},
		{"unknown session", "mtk_unknown", `{"placementId":"` + targets.placementID + `"}`, "SESSION_EXPIRED", http.StatusUnauthorized},
		{"no placement", targets.sessionToken, `{}`, "INVALID_REQUEST", http.StatusBadRequest},
		{"maxGigs above 3", targets.sessionToken, `{"placementId":"` + targets.placementID + `","maxGigs":4}`, "INVALID_REQUEST", http.StatusBadRequest},
		{"maxGigs zero", targets.sessionToken, `{"placementId":"` + targets.placementID + `","maxGigs":0}`, "INVALID_REQUEST", http.StatusBadRequest},
		{"unknown field", targets.sessionToken, `{"placementId":"` + targets.placementID + `","userId":"u"}`, "INVALID_REQUEST", http.StatusBadRequest},
		{"unknown placement", targets.sessionToken, `{"placementId":"plc_missing"}`, "NOT_FOUND", http.StatusNotFound},
		{"another app's placement", targets.sessionToken, `{"placementId":"` + targets.otherPlacementID + `"}`, "NOT_FOUND", http.StatusNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wantError(t, s.adRequest(tc.token, tc.body), tc.status, tc.code)
		})
	}
}

func TestAdRequestsAreOffWithoutASigningKey(t *testing.T) {
	s := newTestServerWithOptions(t, testAdminToken, sessionmodels.Settings{
		TTL: testSessionTTL, RateWindow: time.Minute, PerAppLimit: 1000, PerUserLimit: 1000,
	}, "")
	req := s.doRaw(http.MethodPost, "/v1/ad-requests", `{"placementId":"plc_1"}`)
	if req.Code != http.StatusNotFound && req.Code != http.StatusMethodNotAllowed {
		t.Fatalf("got %d, want the route to be missing", req.Code)
	}
}

func TestAdRequestsPastTheLimitAreRefusedWithRetryAfter(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	body := `{"placementId":"` + targets.placementID + `"}`
	for range testAdRequestLimit {
		if res := s.adRequest(targets.sessionToken, body); res.Status != http.StatusOK {
			t.Fatalf("under the limit: %d %v", res.Status, res.Body)
		}
	}
	res := s.adRequest(targets.sessionToken, body)
	wantError(t, res, http.StatusTooManyRequests, "RATE_LIMITED")
	if res.Header.Get("Retry-After") == "" || res.Body["retryable"] != true {
		t.Fatalf("want Retry-After and retryable, got %v %v", res.Header, res.Body)
	}
}

func TestBlockedBrandsStayOutOfAdRequests(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	s.mustServingCampaign(targets.brandID, targets.placementID, 1000, 4)
	publisherID := targets.publisherID
	base := "/v1/admin/publishers/" + publisherID + "/blocked-brands"

	blocked := s.do(http.MethodPut, base+"/"+targets.brandID, testAdminToken, "")
	if blocked.Status != http.StatusOK || len(blocked.Body["brandIds"].([]any)) != 1 {
		t.Fatalf("block: %d %v", blocked.Status, blocked.Body)
	}
	res := s.adRequest(targets.sessionToken, `{"placementId":"`+targets.placementID+`"}`)
	if res.Status != http.StatusOK || len(res.Body["gigs"].([]any)) != 0 {
		t.Fatalf("blocked brand was offered: %d %v", res.Status, res.Body)
	}
	listed := s.do(http.MethodGet, base, testAdminToken, "")
	if listed.Status != http.StatusOK || listed.Body["brandIds"].([]any)[0] != targets.brandID {
		t.Fatalf("list: %d %v", listed.Status, listed.Body)
	}
	unblocked := s.do(http.MethodDelete, base+"/"+targets.brandID, testAdminToken, "")
	if unblocked.Status != http.StatusOK || len(unblocked.Body["brandIds"].([]any)) != 0 {
		t.Fatalf("unblock: %d %v", unblocked.Status, unblocked.Body)
	}
	if res := s.adRequest(targets.sessionToken, `{"placementId":"`+targets.placementID+`"}`); len(res.Body["gigs"].([]any)) != 1 {
		t.Fatalf("unblocked brand not offered: %v", res.Body)
	}

	wantError(t, s.do(http.MethodPut, base+"/brd_missing", testAdminToken, ""), http.StatusNotFound, "NOT_FOUND")
	wantError(t, s.do(http.MethodGet, "/v1/admin/publishers/pub_missing/blocked-brands", testAdminToken, ""), http.StatusNotFound, "NOT_FOUND")
	wantError(t, s.do(http.MethodPut, base+"/"+targets.brandID, "", ""), http.StatusUnauthorized, "INVALID_ADMIN_TOKEN")
}
