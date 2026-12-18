package routes_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	reconciliationmodels "github.com/Mobtale/mobtale-backend/internal/reconciliation/models"
)

func (s *testServer) reverseEngagement(engagementID, reason string) testResponse {
	s.t.Helper()
	return s.do(http.MethodPost, "/v1/admin/engagements/"+engagementID+"/reverse", testAdminToken, `{"reason":"`+reason+`"}`)
}

func TestAdminReversesAnEngagementOnce(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustEarn(10)
	engagementID := s.queryString(`SELECT id FROM engagements WHERE publisher_id = $1`, targets.publisherID)
	campaignID := s.queryString(`SELECT campaign_id FROM engagements WHERE id = $1`, engagementID)
	budgetBefore := s.campaignBudget(campaignID)

	first := s.reverseEngagement(engagementID, "fraud")
	if first.Status != http.StatusOK || first.Body["creditsReversed"] != 10.0 || first.Body["reason"] != "fraud" {
		t.Fatalf("reverse: %d %v", first.Status, first.Body)
	}
	again := s.reverseEngagement(engagementID, "mistake")
	if again.Status != http.StatusOK || again.Body["reason"] != "fraud" || again.Body["reversedAt"] != first.Body["reversedAt"] {
		t.Fatalf("reverse again: %d %v; want the first reversal back", again.Status, again.Body)
	}

	if b := s.balanceOf(targets.secret, "user-42"); b["balanceCredits"] != 0.0 {
		t.Fatalf("balance after reversal: %v", b)
	}
	if budget := s.campaignBudget(campaignID); budget != budgetBefore+2000 {
		t.Fatalf("budget %v, want the 2000 paise price back on %v", budget, budgetBefore)
	}
	history := s.do(http.MethodGet, "/v1/credits/transactions", targets.sessionToken, "")
	latest := history.Body["items"].([]any)[0].(map[string]any)
	if latest["type"] != "reversed" || latest["amountCredits"] != -10.0 {
		t.Fatalf("latest transaction %v", latest)
	}
	if issue, ok := s.reconcile()[engagementID]; ok {
		t.Fatalf("real reversal flagged: %+v", issue)
	}
}

func TestReversalLeavesSpentOrReservedCreditsAlone(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustEarn(10)
	engagementID := s.queryString(`SELECT id FROM engagements WHERE publisher_id = $1`, targets.publisherID)
	if res := s.reserve(targets.secret, "user-42", "order-1", "4"); res.Status != http.StatusCreated {
		t.Fatalf("reserve: %d %v", res.Status, res.Body)
	}

	wantError(t, s.reverseEngagement(engagementID, "brand_refund"), http.StatusConflict, "INSUFFICIENT_CREDITS")
	if b := s.balanceOf(targets.secret, "user-42"); b["balanceCredits"] != 10.0 || b["reservedCredits"] != 4.0 {
		t.Fatalf("balance after refused reversal: %v", b)
	}
	if reversed := s.queryString(`SELECT (reversed_at IS NOT NULL)::text FROM engagements WHERE id = $1`, engagementID); reversed != "false" {
		t.Fatal("engagement marked reversed although nothing was taken back")
	}
}

func TestReversalOnlyTakesVerifiedEngagements(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	s.mustServingCampaign(targets.brandID, targets.placementID, 2000, 3)
	gig := s.mustGig(targets.sessionToken, targets.placementID)
	started, _ := s.mustStart(targets.sessionToken, gig.deliveryID)

	wantError(t, s.reverseEngagement(started, "fraud"), http.StatusConflict, "ENGAGEMENT_NOT_VERIFIED")
	wantError(t, s.reverseEngagement("eng_missing", "fraud"), http.StatusNotFound, "NOT_FOUND")
	wantError(t, s.reverseEngagement(started, "chargeback"), http.StatusBadRequest, "INVALID_REQUEST")
	if res := s.do(http.MethodPost, "/v1/admin/engagements/"+started+"/reverse", "wrong-token", `{"reason":"fraud"}`); res.Status != http.StatusUnauthorized {
		t.Fatalf("without the admin token: %d %v", res.Status, res.Body)
	}
}

func TestReconciliationFlagsReversalsThatDisagree(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustEarn(10)
	engagementID := s.queryString(`SELECT id FROM engagements WHERE publisher_id = $1`, targets.publisherID)
	s.exec(`UPDATE engagements SET reversed_at = now(), reversal_reason = 'mistake' WHERE id = $1`, engagementID)
	ghost := s.ghostPosting("reverse_credits", fmt.Sprint("reverse:engagement:eng_ghost_", time.Now().UnixNano()), 100, true)

	issues := s.reconcile()
	if issues[engagementID].Check != reconciliationmodels.CheckUnpostedReversal {
		t.Errorf("marked but never posted: %+v", issues[engagementID])
	}
	if issues[fmt.Sprint(ghost)].Check != reconciliationmodels.CheckReversalWithoutEngagement {
		t.Errorf("posted for no reversed engagement: %+v", issues[fmt.Sprint(ghost)])
	}
}
