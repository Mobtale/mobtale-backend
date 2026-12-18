package routes_test

import (
	"net/http"
	"testing"
)

// mustEarn gives user-42 the reward of one verified gig and returns the
// targets with the partner secret.
func (s *testServer) mustEarn(rewardCredits int) adTargets {
	s.t.Helper()
	targets := s.mustAdTargets()
	s.mustServingCampaign(targets.brandID, targets.placementID, 2000, rewardCredits)
	gig := s.mustGig(targets.sessionToken, targets.placementID)
	id, token := s.mustStart(targets.sessionToken, gig.deliveryID)
	if res := s.complete(targets.sessionToken, id, token, gig.optionIDs[0], "k-earn"); res.Status != http.StatusOK {
		s.t.Fatalf("complete: %d %v", res.Status, res.Body)
	}
	return targets
}

func (s *testServer) reserve(secret, partnerUserRef, orderRef string, amountCredits string) testResponse {
	s.t.Helper()
	return s.do(http.MethodPost, "/v1/redemptions", secret,
		`{"partnerUserRef":"`+partnerUserRef+`","orderRef":"`+orderRef+`","amountCredits":`+amountCredits+`}`)
}

func (s *testServer) balanceOf(secret, partnerUserRef string) map[string]any {
	s.t.Helper()
	res := s.do(http.MethodGet, "/v1/credits/balance?partnerUserRef="+partnerUserRef, secret, "")
	if res.Status != http.StatusOK {
		s.t.Fatalf("balance: %d %v", res.Status, res.Body)
	}
	return res.Body
}

func TestPartnerReservesThenConfirmsCreditsForAnOrder(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustEarn(10)

	created := s.reserve(targets.secret, "user-42", "order-1", "6")
	if created.Status != http.StatusCreated || created.Body["status"] != "reserved" || created.Body["amountPaise"] != 600.0 {
		t.Fatalf("reserve: %d %v", created.Status, created.Body)
	}
	id := created.Body["redemptionId"].(string)
	again := s.reserve(targets.secret, "user-42", "order-1", "6")
	if again.Status != http.StatusOK || again.Body["redemptionId"] != id {
		t.Fatalf("same order again: %d %v", again.Status, again.Body)
	}
	wantError(t, s.reserve(targets.secret, "user-42", "order-1", "7"), http.StatusConflict, "IDEMPOTENCY_CONFLICT")

	held := s.balanceOf(targets.secret, "user-42")
	if held["balanceCredits"] != 10.0 || held["reservedCredits"] != 6.0 || held["availableCredits"] != 4.0 {
		t.Fatalf("balance while reserved: %v", held)
	}
	wantError(t, s.reserve(targets.secret, "user-42", "order-2", "5"), http.StatusConflict, "INSUFFICIENT_CREDITS")

	for i := 0; i < 2; i++ {
		confirmed := s.do(http.MethodPost, "/v1/redemptions/"+id+"/confirm", targets.secret, "")
		if confirmed.Status != http.StatusOK || confirmed.Body["status"] != "confirmed" {
			t.Fatalf("confirm %d: %d %v", i, confirmed.Status, confirmed.Body)
		}
	}
	spent := s.balanceOf(targets.secret, "user-42")
	if spent["balanceCredits"] != 4.0 || spent["reservedCredits"] != 0.0 || spent["availableCredits"] != 4.0 {
		t.Fatalf("balance after confirm: %v", spent)
	}
	wantError(t, s.do(http.MethodPost, "/v1/redemptions/"+id+"/cancel", targets.secret, ""), http.StatusConflict, "REDEMPTION_NOT_RESERVED")

	history := s.do(http.MethodGet, "/v1/credits/transactions", targets.sessionToken, "")
	first := history.Body["items"].([]any)[0].(map[string]any)
	if first["type"] != "redeemed" || first["amountCredits"] != -6.0 || first["orderRef"] != "order-1" {
		t.Fatalf("latest transaction %v", first)
	}
}

func TestCancelledReservationsReleaseCredits(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustEarn(10)
	id := s.reserve(targets.secret, "user-42", "order-1", "8").Body["redemptionId"].(string)

	for i := 0; i < 2; i++ {
		cancelled := s.do(http.MethodPost, "/v1/redemptions/"+id+"/cancel", targets.secret, "")
		if cancelled.Status != http.StatusOK || cancelled.Body["status"] != "cancelled" {
			t.Fatalf("cancel %d: %d %v", i, cancelled.Status, cancelled.Body)
		}
	}
	wantError(t, s.do(http.MethodPost, "/v1/redemptions/"+id+"/confirm", targets.secret, ""), http.StatusConflict, "REDEMPTION_NOT_RESERVED")
	if b := s.balanceOf(targets.secret, "user-42"); b["availableCredits"] != 10.0 {
		t.Fatalf("balance after cancel: %v", b)
	}
	if res := s.reserve(targets.secret, "user-42", "order-2", "10"); res.Status != http.StatusCreated {
		t.Fatalf("reserve all after cancel: %d %v", res.Status, res.Body)
	}
}

func TestRedemptionsRejectBadInputAndStrangers(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustEarn(10)
	id := s.reserve(targets.secret, "user-42", "order-1", "1").Body["redemptionId"].(string)

	wantError(t, s.reserve(targets.secret, "user-42", "order-2", "0"), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.reserve(targets.secret, "user-42", "", "1"), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.reserve(targets.secret, "someone@example.com", "order-2", "1"), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.do(http.MethodPost, "/v1/redemptions", targets.secret, `{"partnerUserRef":"user-42","orderRef":"o","amountCredits":1.5}`), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.reserve(targets.secret, "never-seen", "order-2", "1"), http.StatusConflict, "INSUFFICIENT_CREDITS")
	wantError(t, s.reserve("", "user-42", "order-2", "1"), http.StatusUnauthorized, "INVALID_API_SECRET")
	wantError(t, s.do(http.MethodPost, "/v1/redemptions/"+id+"/confirm", targets.sessionToken, ""), http.StatusUnauthorized, "INVALID_API_SECRET")
	wantError(t, s.do(http.MethodPost, "/v1/redemptions/rdm_missing/confirm", targets.secret, ""), http.StatusNotFound, "NOT_FOUND")

	otherSecret, _ := s.mustSecret("live")
	wantError(t, s.do(http.MethodPost, "/v1/redemptions/"+id+"/confirm", otherSecret, ""), http.StatusNotFound, "NOT_FOUND")
	wantError(t, s.do(http.MethodPost, "/v1/redemptions/"+id+"/cancel", otherSecret, ""), http.StatusNotFound, "NOT_FOUND")
}
