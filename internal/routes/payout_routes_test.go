package routes_test

import (
	"net/http"
	"testing"
)

func (s *testServer) payOut(publisherID, ref, amountPaise string) testResponse {
	s.t.Helper()
	return s.do(http.MethodPost, "/v1/admin/publishers/"+publisherID+"/payouts", testAdminToken,
		`{"payoutRef":"`+ref+`","amountPaise":`+amountPaise+`}`)
}

func (s *testServer) payable(publisherID string) testResponse {
	s.t.Helper()
	return s.do(http.MethodGet, "/v1/admin/publishers/"+publisherID+"/payable", testAdminToken, "")
}

func TestAdminPaysAPublisherWhatItEarned(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustEarn(10)
	// A 2000 paise price, 1000 to the user and half the rest to the publisher;
	// then the user spends 400 of the 1000 with the publisher.
	id := s.reserve(targets.secret, "user-42", "order-1", "4").Body["redemptionId"].(string)
	if res := s.do(http.MethodPost, "/v1/redemptions/"+id+"/confirm", targets.secret, ""); res.Status != http.StatusOK {
		t.Fatalf("confirm: %d %v", res.Status, res.Body)
	}
	owed := s.payable(targets.publisherID)
	if owed.Status != http.StatusOK || owed.Body["owedPaise"] != 900.0 || owed.Body["redeemedPaise"] != 400.0 ||
		owed.Body["revenueSharePaise"] != 500.0 || owed.Body["paidOutPaise"] != 0.0 {
		t.Fatalf("payable: %d %v", owed.Status, owed.Body)
	}

	first := s.payOut(targets.publisherID, "UTR-1", "700")
	if first.Status != http.StatusCreated || first.Body["owedPaise"] != 200.0 {
		t.Fatalf("pay out: %d %v", first.Status, first.Body)
	}
	again := s.payOut(targets.publisherID, "UTR-1", "700")
	if again.Status != http.StatusOK || again.Body["payoutId"] != first.Body["payoutId"] {
		t.Fatalf("same payout again: %d %v", again.Status, again.Body)
	}
	wantError(t, s.payOut(targets.publisherID, "UTR-1", "100"), http.StatusConflict, "IDEMPOTENCY_CONFLICT")
	wantError(t, s.payOut(targets.publisherID, "UTR-2", "201"), http.StatusConflict, "PAYOUT_EXCEEDS_PAYABLE")
	if after := s.payable(targets.publisherID); after.Body["owedPaise"] != 200.0 || after.Body["redeemedPaise"] != 0.0 || after.Body["paidOutPaise"] != 700.0 {
		t.Fatalf("payable after: %v", after.Body)
	}
}

func TestPaidOutEngagementCannotBeReversed(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustEarn(10)
	engagementID := s.queryString(`SELECT id FROM engagements WHERE publisher_id = $1`, targets.publisherID)
	if res := s.payOut(targets.publisherID, "UTR-all", "500"); res.Status != http.StatusCreated {
		t.Fatalf("pay out: %d %v", res.Status, res.Body)
	}

	wantError(t, s.reverseEngagement(engagementID, "fraud"), http.StatusConflict, "REVERSAL_NOT_COVERED")
	if b := s.balanceOf(targets.secret, "user-42"); b["balanceCredits"] != 10.0 {
		t.Fatalf("balance after refused reversal: %v", b)
	}
}

func TestPayoutRequestsAreChecked(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	wantError(t, s.payOut("pub_missing", "UTR-1", "100"), http.StatusNotFound, "NOT_FOUND")
	wantError(t, s.payable("pub_missing"), http.StatusNotFound, "NOT_FOUND")
	publisherID := s.mustCreate("/v1/admin/publishers", `{"name":"Shoply"}`, "publisherId")
	wantError(t, s.payOut(publisherID, "UTR-1", "0"), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.payOut(publisherID, "", "100"), http.StatusBadRequest, "INVALID_REQUEST")
	if res := s.do(http.MethodGet, "/v1/admin/publishers/"+publisherID+"/payable", "wrong-token", ""); res.Status != http.StatusUnauthorized {
		t.Fatalf("without the admin token: %d", res.Status)
	}
}
