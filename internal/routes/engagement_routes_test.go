package routes_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/platform/sdkclient"
)

type gigOffer struct {
	deliveryID string
	optionIDs  []string
}

// mustGig asks for gigs on the placement and returns the first one.
func (s *testServer) mustGig(sessionToken, placementID string) gigOffer {
	s.t.Helper()
	res := s.adRequest(sessionToken, `{"placementId":"`+placementID+`"}`)
	gigs, _ := res.Body["gigs"].([]any)
	if res.Status != http.StatusOK || len(gigs) == 0 {
		s.t.Fatalf("ad request: %d %v", res.Status, res.Body)
	}
	gig := gigs[0].(map[string]any)
	offer := gigOffer{deliveryID: gig["deliveryId"].(string)}
	for _, o := range gig["poll"].(map[string]any)["options"].([]any) {
		offer.optionIDs = append(offer.optionIDs, o.(map[string]any)["optionId"].(string))
	}
	return offer
}

func (s *testServer) startEngagement(sessionToken, deliveryID string) testResponse {
	s.t.Helper()
	return s.doWithHeaders(http.MethodPost, "/v1/engagement-sessions", sessionToken, `{"deliveryId":"`+deliveryID+`"}`, sdkHeaders)
}

func (s *testServer) mustStart(sessionToken, deliveryID string) (engagementID, startToken string) {
	s.t.Helper()
	res := s.startEngagement(sessionToken, deliveryID)
	if res.Status != http.StatusCreated {
		s.t.Fatalf("start: %d %v", res.Status, res.Body)
	}
	return res.Body["engagementId"].(string), res.Body["startToken"].(string)
}

func (s *testServer) complete(sessionToken, engagementID, startToken, optionID, key string) testResponse {
	s.t.Helper()
	return s.completeWithHeaders(sessionToken, engagementID, startToken, optionID, key, sdkHeaders)
}

func (s *testServer) completeWithHeaders(sessionToken, engagementID, startToken, optionID, key string, headers map[string]string) testResponse {
	s.t.Helper()
	body := `{"startToken":"` + startToken + `","answerOptionId":"` + optionID + `","idempotencyKey":"` + key + `","clientCompletedAt":"2000-01-01T00:00:00Z"}`
	return s.doWithHeaders(http.MethodPost, "/v1/engagements/"+engagementID+"/complete", sessionToken, body, headers)
}

func (s *testServer) mustSession(secret, partnerUserRef string) string {
	s.t.Helper()
	res := s.do(http.MethodPost, "/v1/sdk/sessions", secret, `{"partnerUserRef":"`+partnerUserRef+`"}`)
	if res.Status != http.StatusCreated {
		s.t.Fatalf("session: %d %v", res.Status, res.Body)
	}
	return res.Body["sessionToken"].(string)
}

func (s *testServer) campaignBudget(campaignID string) float64 {
	s.t.Helper()
	res := s.do(http.MethodGet, "/v1/admin/campaigns/"+campaignID, testAdminToken, "")
	if res.Status != http.StatusOK {
		s.t.Fatalf("get campaign: %d %v", res.Status, res.Body)
	}
	return res.Body["budgetPaise"].(float64)
}

func TestUserStartsAndCompletesAGigAndIsPaidOnce(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	campaignID := s.mustServingCampaign(targets.brandID, targets.placementID, 1000, 4)
	gig := s.mustGig(targets.sessionToken, targets.placementID)

	started := s.startEngagement(targets.sessionToken, gig.deliveryID)
	if started.Status != http.StatusCreated || started.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("start: %d %v %v", started.Status, started.Header, started.Body)
	}
	engagementID, startToken := started.Body["engagementId"].(string), started.Body["startToken"].(string)
	if !strings.HasPrefix(engagementID, "eng_") {
		t.Fatalf("engagementId %q", engagementID)
	}
	again := s.startEngagement(targets.sessionToken, gig.deliveryID)
	if again.Status != http.StatusOK || again.Body["engagementId"] != engagementID || again.Body["startToken"] != startToken {
		t.Fatalf("second start: %d %v, want the same engagement with 200", again.Status, again.Body)
	}

	done := s.complete(targets.sessionToken, engagementID, startToken, gig.optionIDs[0], "k-1")
	if done.Status != http.StatusOK || done.Body["status"] != "verified" || done.Body["creditsEarned"] != 4.0 || done.Body["balanceCredits"] != 4.0 {
		t.Fatalf("complete: %d %v", done.Status, done.Body)
	}
	retry := s.complete(targets.sessionToken, engagementID, startToken, gig.optionIDs[0], "k-1")
	if retry.Status != http.StatusOK || retry.Body["creditsEarned"] != 4.0 || retry.Body["balanceCredits"] != 4.0 {
		t.Fatalf("retry: %d %v, want the original result", retry.Status, retry.Body)
	}
	wantError(t, s.complete(targets.sessionToken, engagementID, startToken, gig.optionIDs[0], "k-2"), http.StatusConflict, "IDEMPOTENCY_CONFLICT")

	if budget := s.campaignBudget(campaignID); budget != 50000-1000 {
		t.Fatalf("budget %v, want the price taken once", budget)
	}
	balance := s.doWithHeaders(http.MethodGet, "/v1/credits/balance", targets.sessionToken, "", sdkHeaders)
	if balance.Status != http.StatusOK || balance.Body["balanceCredits"] != 4.0 || balance.Body["availableCredits"] != 4.0 || balance.Body["reservedCredits"] != 0.0 {
		t.Fatalf("balance: %d %v", balance.Status, balance.Body)
	}
	if balance.Body["credit"].(map[string]any)["name"] != "Coins" {
		t.Fatalf("credit definition %v", balance.Body["credit"])
	}
	history := s.do(http.MethodGet, "/v1/credits/transactions", targets.sessionToken, "")
	items := history.Body["items"].([]any)
	if history.Status != http.StatusOK || len(items) != 1 || history.Body["nextCursor"] != nil {
		t.Fatalf("transactions: %d %v", history.Status, history.Body)
	}
	item := items[0].(map[string]any)
	if item["type"] != "earned" || item["amountCredits"] != 4.0 || item["brandName"] != "Mango Fizz" {
		t.Fatalf("transaction %v", item)
	}
}

func TestPartnerBackendReadsTheWalletWithItsSecret(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	s.mustServingCampaign(targets.brandID, targets.placementID, 1000, 4)
	gig := s.mustGig(targets.sessionToken, targets.placementID)
	id, token := s.mustStart(targets.sessionToken, gig.deliveryID)
	if res := s.complete(targets.sessionToken, id, token, gig.optionIDs[1], "k-1"); res.Status != http.StatusOK {
		t.Fatalf("complete: %d %v", res.Status, res.Body)
	}

	balance := s.do(http.MethodGet, "/v1/credits/balance?partnerUserRef=user-42", targets.secret, "")
	if balance.Status != http.StatusOK || balance.Body["balanceCredits"] != 4.0 {
		t.Fatalf("balance by secret: %d %v", balance.Status, balance.Body)
	}
	history := s.do(http.MethodGet, "/v1/credits/transactions?partnerUserRef=user-42&limit=1", targets.secret, "")
	if history.Status != http.StatusOK || len(history.Body["items"].([]any)) != 1 {
		t.Fatalf("history by secret: %d %v", history.Status, history.Body)
	}
	stranger := s.do(http.MethodGet, "/v1/credits/balance?partnerUserRef=never-seen", targets.secret, "")
	if stranger.Status != http.StatusOK || stranger.Body["balanceCredits"] != 0.0 {
		t.Fatalf("unknown user: %d %v, want a zero balance", stranger.Status, stranger.Body)
	}
	empty := s.do(http.MethodGet, "/v1/credits/transactions?partnerUserRef=never-seen", targets.secret, "")
	if empty.Status != http.StatusOK || len(empty.Body["items"].([]any)) != 0 {
		t.Fatalf("unknown user history: %d %v", empty.Status, empty.Body)
	}

	wantError(t, s.do(http.MethodGet, "/v1/credits/balance", targets.secret, ""), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.do(http.MethodGet, "/v1/credits/balance?partnerUserRef=user-42", "", ""), http.StatusUnauthorized, "INVALID_API_SECRET")
	wantError(t, s.do(http.MethodGet, "/v1/credits/transactions?partnerUserRef=user-42&cursor=nope", targets.secret, ""), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.do(http.MethodGet, "/v1/credits/transactions?partnerUserRef=user-42&limit=0", targets.secret, ""), http.StatusBadRequest, "INVALID_REQUEST")
}

func TestTooFastCompletionsAreRejectedForGood(t *testing.T) {
	s := newTestServerWithMinWatch(t, 9500)
	targets := s.mustAdTargets()
	s.mustServingCampaign(targets.brandID, targets.placementID, 1000, 4)
	gig := s.mustGig(targets.sessionToken, targets.placementID)
	id, token := s.mustStart(targets.sessionToken, gig.deliveryID)

	res := s.complete(targets.sessionToken, id, token, gig.optionIDs[0], "k-1")
	wantError(t, res, http.StatusUnprocessableEntity, "FRAUD_DETECTED")
	if strings.Contains(res.Body["message"].(string), "fast") {
		t.Fatalf("the reason leaked to the SDK: %v", res.Body)
	}
	wantError(t, s.complete(targets.sessionToken, id, token, gig.optionIDs[0], "k-1"), http.StatusUnprocessableEntity, "FRAUD_DETECTED")
	balance := s.do(http.MethodGet, "/v1/credits/balance", targets.sessionToken, "")
	if balance.Body["balanceCredits"] != 0.0 {
		t.Fatalf("balance %v after a rejection", balance.Body)
	}
}

func TestCompletionFromAnotherDeviceIsRejected(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	s.mustServingCampaign(targets.brandID, targets.placementID, 1000, 4)
	gig := s.mustGig(targets.sessionToken, targets.placementID)
	id, token := s.mustStart(targets.sessionToken, gig.deliveryID)

	otherDevice := map[string]string{
		sdkclient.HeaderVersion:  "1.0.0",
		sdkclient.HeaderPlatform: "android",
		sdkclient.HeaderDeviceID: "device-2",
	}
	wantError(t, s.completeWithHeaders(targets.sessionToken, id, token, gig.optionIDs[0], "k-1", otherDevice), http.StatusUnprocessableEntity, "FRAUD_DETECTED")
}

func TestCompletionChecksWhoAndWhatIsBeingCompleted(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	s.mustServingCampaign(targets.brandID, targets.placementID, 1000, 4)
	gig := s.mustGig(targets.sessionToken, targets.placementID)
	id, token := s.mustStart(targets.sessionToken, gig.deliveryID)
	otherUser := s.mustSession(targets.secret, "user-7")

	wantError(t, s.complete(otherUser, id, token, gig.optionIDs[0], "k-1"), http.StatusNotFound, "NOT_FOUND")
	wantError(t, s.complete(targets.sessionToken, "eng_missing", token, gig.optionIDs[0], "k-1"), http.StatusNotFound, "NOT_FOUND")
	wantError(t, s.complete(targets.sessionToken, id, "forged", gig.optionIDs[0], "k-1"), http.StatusUnprocessableEntity, "START_TOKEN_INVALID")
	wantError(t, s.complete(targets.sessionToken, id, token, "not-an-option", "k-1"), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.complete(targets.sessionToken, id, token, gig.optionIDs[0], ""), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.startEngagement(otherUser, gig.deliveryID), http.StatusUnprocessableEntity, "DELIVERY_INVALID")
	wantError(t, s.startEngagement(targets.sessionToken, "dlv_forged"), http.StatusUnprocessableEntity, "DELIVERY_INVALID")
	wantError(t, s.doWithHeaders(http.MethodPost, "/v1/engagement-sessions", targets.sessionToken, `{}`, sdkHeaders), http.StatusBadRequest, "INVALID_REQUEST")

	// The bad attempts above did not use up the engagement.
	if res := s.complete(targets.sessionToken, id, token, gig.optionIDs[0], "k-1"); res.Status != http.StatusOK {
		t.Fatalf("complete after bad attempts: %d %v", res.Status, res.Body)
	}
}

func TestSecondCompletionOfACampaignTheSameDayHitsTheCap(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	// One campaign on two placements gives the user two open deliveries of it.
	secondPlacementID := s.mustCreate("/v1/admin/apps/"+targets.appID+"/placements", `{"name":"Home banner","gigTypes":["video_poll"]}`, "placementId")
	body := strings.Replace(campaignBody(targets.brandID, targets.placementID, 1000, 4),
		`"placementIds": ["`+targets.placementID+`"]`, `"placementIds": ["`+targets.placementID+`","`+secondPlacementID+`"]`, 1)
	campaignID := s.mustCreate("/v1/admin/campaigns", body, "campaignId")
	if res := s.do(http.MethodPost, "/v1/admin/campaigns/"+campaignID+"/fund", testAdminToken, `{"amountPaise":50000,"idempotencyKey":"fund-1"}`); res.Status != http.StatusOK {
		t.Fatalf("fund: %d %v", res.Status, res.Body)
	}
	if res := s.do(http.MethodPost, "/v1/admin/campaigns/"+campaignID+"/approve", testAdminToken, ""); res.Status != http.StatusOK {
		t.Fatalf("approve: %d %v", res.Status, res.Body)
	}
	first := s.mustGig(targets.sessionToken, targets.placementID)
	second := s.mustGig(targets.sessionToken, secondPlacementID)
	id1, token1 := s.mustStart(targets.sessionToken, first.deliveryID)
	id2, token2 := s.mustStart(targets.sessionToken, second.deliveryID)

	if res := s.complete(targets.sessionToken, id1, token1, first.optionIDs[0], "k-1"); res.Status != http.StatusOK {
		t.Fatalf("first: %d %v", res.Status, res.Body)
	}
	wantError(t, s.complete(targets.sessionToken, id2, token2, second.optionIDs[0], "k-2"), http.StatusConflict, "DAILY_CAP_REACHED")
	if budget := s.campaignBudget(campaignID); budget != 50000-1000 {
		t.Fatalf("budget %v, want only the first completion paid", budget)
	}
}

func TestAPausedCampaignCannotBeStarted(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	campaignID := s.mustServingCampaign(targets.brandID, targets.placementID, 1000, 4)
	gig := s.mustGig(targets.sessionToken, targets.placementID)
	if res := s.do(http.MethodPost, "/v1/admin/campaigns/"+campaignID+"/pause", testAdminToken, ""); res.Status != http.StatusOK {
		t.Fatalf("pause: %d %v", res.Status, res.Body)
	}
	wantError(t, s.startEngagement(targets.sessionToken, gig.deliveryID), http.StatusConflict, "CAMPAIGN_STATE_CONFLICT")
}

func TestStartedGigStillPaysAfterTheCampaignIsPaused(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	campaignID := s.mustServingCampaign(targets.brandID, targets.placementID, 1000, 4)
	gig := s.mustGig(targets.sessionToken, targets.placementID)
	id, token := s.mustStart(targets.sessionToken, gig.deliveryID)
	if res := s.do(http.MethodPost, "/v1/admin/campaigns/"+campaignID+"/pause", testAdminToken, ""); res.Status != http.StatusOK {
		t.Fatalf("pause: %d %v", res.Status, res.Body)
	}
	if res := s.complete(targets.sessionToken, id, token, gig.optionIDs[0], "k-1"); res.Status != http.StatusOK {
		t.Fatalf("complete after pause: %d %v", res.Status, res.Body)
	}
}

func TestSandboxCompletionsPayCreditsWithoutChargingTheBrand(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	campaignID := s.mustServingCampaign(targets.brandID, targets.placementID, 1000, 4)
	issued := s.do(http.MethodPost, "/v1/admin/apps/"+targets.appID+"/api-credentials", testAdminToken, `{"environment":"sandbox"}`)
	if issued.Status != http.StatusCreated {
		t.Fatalf("sandbox secret: %d %v", issued.Status, issued.Body)
	}
	tester := s.mustSession(issued.Body["secret"].(string), "tester")
	gig := s.mustGig(tester, targets.placementID)
	id, token := s.mustStart(tester, gig.deliveryID)

	res := s.complete(tester, id, token, gig.optionIDs[0], "k-1")
	if res.Status != http.StatusOK || res.Body["creditsEarned"] != 4.0 {
		t.Fatalf("sandbox complete: %d %v", res.Status, res.Body)
	}
	if budget := s.campaignBudget(campaignID); budget != 50000 {
		t.Fatalf("budget %v, want a sandbox completion to charge nothing", budget)
	}
}

func TestEngagementsAreOffWithoutASigningKey(t *testing.T) {
	s := newTestServerWithOptions(t, testAdminToken, testSessions(), "")
	if rec := s.doRaw(http.MethodPost, "/v1/engagement-sessions", `{"deliveryId":"dlv_x"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("engagement-sessions without a signing key: %d, want 404", rec.Code)
	}
}

func TestStartedGigStillPaysAfterTheCampaignIsEnded(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	campaignID := s.mustServingCampaign(targets.brandID, targets.placementID, 1000, 4)
	gig := s.mustGig(targets.sessionToken, targets.placementID)
	id, token := s.mustStart(targets.sessionToken, gig.deliveryID)

	ended := s.do(http.MethodPost, "/v1/admin/campaigns/"+campaignID+"/end", testAdminToken, "")
	if ended.Status != http.StatusOK || ended.Body["budgetPaise"] != 1000.0 || ended.Body["refundedAt"] != nil {
		t.Fatalf("end: %d %v; want the started gig's 1000 kept back and the refund not finished", ended.Status, ended.Body)
	}
	res := s.complete(targets.sessionToken, id, token, gig.optionIDs[0], "k-1")
	if res.Status != http.StatusOK || res.Body["creditsEarned"] != 4.0 {
		t.Fatalf("complete after end: %d %v", res.Status, res.Body)
	}
	if budget := s.campaignBudget(campaignID); budget != 0 {
		t.Fatalf("budget %v, want the kept-back price spent on the gig", budget)
	}
}

func TestAnEndedCampaignCannotBeStarted(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	campaignID := s.mustServingCampaign(targets.brandID, targets.placementID, 1000, 4)
	gig := s.mustGig(targets.sessionToken, targets.placementID)
	if res := s.do(http.MethodPost, "/v1/admin/campaigns/"+campaignID+"/end", testAdminToken, ""); res.Status != http.StatusOK {
		t.Fatalf("end: %d %v", res.Status, res.Body)
	}
	wantError(t, s.startEngagement(targets.sessionToken, gig.deliveryID), http.StatusConflict, "CAMPAIGN_STATE_CONFLICT")
}
