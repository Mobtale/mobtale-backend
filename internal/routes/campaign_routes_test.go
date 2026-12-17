package routes_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// mustCampaignTargets sets up a brand and a placement through the admin
// routes and returns their ids.
func (s *testServer) mustCampaignTargets() (brandID, placementID string) {
	s.t.Helper()
	brandID = s.mustCreate("/v1/admin/brands", `{"name":"Mango Fizz"}`, "brandId")
	publisherID := s.mustCreate("/v1/admin/publishers", `{"name":"Shoply"}`, "publisherId")
	appID := s.mustCreate("/v1/admin/publishers/"+publisherID+"/apps", `{"name":"Shoply Android","platform":"android"}`, "appId")
	placementID = s.mustCreate("/v1/admin/apps/"+appID+"/placements", `{"name":"Earn tab","gigTypes":["video_poll"]}`, "placementId")
	return brandID, placementID
}

func campaignBody(brandID, placementID string, pricePaise, rewardCredits int) string {
	return fmt.Sprintf(`{
		"brandId": %q,
		"name": "Mango Fizz launch",
		"gigType": "video_poll",
		"pricePaise": %d,
		"rewardCredits": %d,
		"startsAt": "2026-01-01T00:00:00Z",
		"endsAt": "2099-01-01T00:00:00Z",
		"placementIds": [%q],
		"creative": {
			"durationMs": 15000,
			"thumbnailUrl": "https://cdn.example.com/thumb.jpg",
			"renditions": [{"heightPx": 480, "url": "https://cdn.example.com/480.mp4"}]
		},
		"poll": {"question": "Which flavour next?", "options": ["Mango", "Lime"], "timeLimitSeconds": 30}
	}`, brandID, pricePaise, rewardCredits, placementID)
}

func TestAdminRunsACampaignFromDraftToEnded(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	brandID, placementID := s.mustCampaignTargets()

	created := s.do(http.MethodPost, "/v1/admin/campaigns", testAdminToken, campaignBody(brandID, placementID, 1000, 4))
	if created.Status != http.StatusCreated || created.Body["status"] != "draft" || created.Body["budgetPaise"] != float64(0) {
		t.Fatalf("create: %d %v", created.Status, created.Body)
	}
	id := created.Body["campaignId"].(string)
	base := "/v1/admin/campaigns/" + id
	options := created.Body["poll"].(map[string]any)["options"].([]any)
	if options[0].(map[string]any)["optionId"] != "opt_1" {
		t.Fatalf("poll options = %v", options)
	}

	wantError(t, s.do(http.MethodPost, base+"/approve", testAdminToken, ""), http.StatusConflict, "BUDGET_EXHAUSTED")

	funded := s.do(http.MethodPost, base+"/fund", testAdminToken, `{"amountPaise":50000,"idempotencyKey":"invoice-1"}`)
	if funded.Status != http.StatusOK || funded.Body["budgetPaise"] != float64(50000) {
		t.Fatalf("fund: %d %v", funded.Status, funded.Body)
	}
	retried := s.do(http.MethodPost, base+"/fund", testAdminToken, `{"amountPaise":50000,"idempotencyKey":"invoice-1"}`)
	if retried.Status != http.StatusOK || retried.Body["budgetPaise"] != float64(50000) {
		t.Fatalf("fund retry: %d %v", retried.Status, retried.Body)
	}
	wantError(t, s.do(http.MethodPost, base+"/fund", testAdminToken, `{"amountPaise":7,"idempotencyKey":"invoice-1"}`), http.StatusConflict, "IDEMPOTENCY_CONFLICT")

	for _, step := range []struct{ action, status string }{
		{"approve", "active"}, {"pause", "paused"}, {"resume", "active"}, {"end", "ended"},
	} {
		res := s.do(http.MethodPost, base+"/"+step.action, testAdminToken, "")
		if res.Status != http.StatusOK || res.Body["status"] != step.status {
			t.Fatalf("%s: %d %v", step.action, res.Status, res.Body)
		}
	}
	wantError(t, s.do(http.MethodPost, base+"/resume", testAdminToken, ""), http.StatusConflict, "CAMPAIGN_STATE_CONFLICT")
	wantError(t, s.do(http.MethodPost, base+"/fund", testAdminToken, `{"amountPaise":100,"idempotencyKey":"late"}`), http.StatusConflict, "CAMPAIGN_STATE_CONFLICT")

	got := s.do(http.MethodGet, base, testAdminToken, "")
	if got.Status != http.StatusOK || got.Body["status"] != "ended" || got.Body["budgetPaise"] != float64(50000) || got.Body["endsAt"] == nil {
		t.Fatalf("get: %d %v", got.Status, got.Body)
	}
}

func TestCampaignRoutesRejectBadInputWithContractErrors(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	brandID, placementID := s.mustCampaignTargets()
	draft := s.mustCreate("/v1/admin/campaigns", campaignBody(brandID, placementID, 1000, 4), "campaignId")

	cases := []struct {
		name, method, path, body string
		status                   int
		code                     string
	}{
		{"reward worth the price", http.MethodPost, "/v1/admin/campaigns", campaignBody(brandID, placementID, 1000, 10), http.StatusBadRequest, "INVALID_REQUEST"},
		{"not json", http.MethodPost, "/v1/admin/campaigns", `{"brandId":`, http.StatusBadRequest, "INVALID_REQUEST"},
		{"fractional price", http.MethodPost, "/v1/admin/campaigns", strings.Replace(campaignBody(brandID, placementID, 1000, 4), `"pricePaise": 1000`, `"pricePaise": 10.5`, 1), http.StatusBadRequest, "INVALID_REQUEST"},
		{"http video url", http.MethodPost, "/v1/admin/campaigns", strings.Replace(campaignBody(brandID, placementID, 1000, 4), "https://cdn.example.com/480.mp4", "http://cdn.example.com/480.mp4", 1), http.StatusBadRequest, "INVALID_REQUEST"},
		{"unknown field", http.MethodPost, "/v1/admin/campaigns/" + draft + "/fund", `{"amountPaise":1,"idempotencyKey":"k","currency":"INR"}`, http.StatusBadRequest, "INVALID_REQUEST"},
		{"zero funding", http.MethodPost, "/v1/admin/campaigns/" + draft + "/fund", `{"amountPaise":0,"idempotencyKey":"k"}`, http.StatusBadRequest, "INVALID_REQUEST"},
		{"unknown brand", http.MethodPost, "/v1/admin/campaigns", campaignBody("brd_missing", placementID, 1000, 4), http.StatusNotFound, "NOT_FOUND"},
		{"unknown placement", http.MethodPost, "/v1/admin/campaigns", campaignBody(brandID, "plc_missing", 1000, 4), http.StatusNotFound, "NOT_FOUND"},
		{"unknown campaign", http.MethodGet, "/v1/admin/campaigns/cmp_missing", "", http.StatusNotFound, "NOT_FOUND"},
		{"unknown campaign fund", http.MethodPost, "/v1/admin/campaigns/cmp_missing/fund", `{"amountPaise":1,"idempotencyKey":"k"}`, http.StatusNotFound, "NOT_FOUND"},
		{"pause a draft", http.MethodPost, "/v1/admin/campaigns/" + draft + "/pause", "", http.StatusConflict, "CAMPAIGN_STATE_CONFLICT"},
		{"no admin token", http.MethodGet, "/v1/admin/campaigns/" + draft, "", http.StatusUnauthorized, "INVALID_ADMIN_TOKEN"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			token := testAdminToken
			if c.code == "INVALID_ADMIN_TOKEN" {
				token = ""
			}
			wantError(t, s.do(c.method, c.path, token, c.body), c.status, c.code)
		})
	}
}
