package routes_test

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// Made-up details in the shape of Indian bank and tax numbers.
const (
	testPayoutProfile = `{"accountHolderName":"Shoply  Media Pvt Ltd","registeredAddress":"12 Test Lane, Siliguri 734001","accountNumber":"0001 2345 6789","ifsc":"test0abc123","pan":"abcde1234f","gstin":"27ABCDE1234F1Z5"}`
	testAccountNumber = "000123456789"
)

func (s *testServer) mustTeammate(owner, role string) string {
	s.t.Helper()
	email := role + time.Now().Format("150405.000000") + "@shoply.in"
	invited := s.do(http.MethodPost, "/v1/dashboard/team/invites", owner, `{"name":"Asha","email":"`+email+`","teamRole":"`+role+`"}`)
	if invited.Status != http.StatusCreated {
		s.t.Fatalf("invite %s: %d %v", role, invited.Status, invited.Body)
	}
	joined := s.do(http.MethodPost, "/v1/auth/accept-invite", "", `{"email":"`+email+`","inviteCode":"`+invited.Body["inviteCode"].(string)+`","password":"asha's password"}`)
	token, _ := joined.Body["sessionToken"].(string)
	if token == "" {
		s.t.Fatalf("accept %s: %d %v", role, joined.Status, joined.Body)
	}
	return token
}

func TestAnOwnerSetsPayoutDetailsThatOnlyMobtaleSeesInFull(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	tokens := s.mustDashboardTokens(targets)
	owner := tokens.publisher
	editor, viewer := s.mustTeammate(owner, "editor"), s.mustTeammate(owner, "viewer")
	profilePath := "/v1/admin/publishers/" + targets.publisherID + "/payout-profile"

	wantError(t, s.do(http.MethodGet, "/v1/dashboard/payout-profile", owner, ""), http.StatusNotFound, "NOT_FOUND")
	wantError(t, s.do(http.MethodPut, "/v1/dashboard/payout-profile", editor, testPayoutProfile), http.StatusForbidden, "FORBIDDEN")
	wantError(t, s.do(http.MethodPut, "/v1/dashboard/payout-profile", viewer, testPayoutProfile), http.StatusForbidden, "READ_ONLY")
	wantError(t, s.do(http.MethodPut, "/v1/dashboard/payout-profile", owner, strings.Replace(testPayoutProfile, "0001 2345 6789", "12AB", 1)), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.do(http.MethodPut, "/v1/dashboard/payout-profile", owner, strings.Replace(testPayoutProfile, "27ABCDE1234F1Z5", "27ZZZZZ9999Z1Z5", 1)), http.StatusBadRequest, "INVALID_REQUEST")

	saved := s.do(http.MethodPut, "/v1/dashboard/payout-profile", owner, testPayoutProfile)
	if saved.Status != http.StatusOK || saved.Body["accountNumberLast4"] != "6789" || saved.Body["ifsc"] != "TEST0ABC123" ||
		saved.Body["panLast4"] != "234F" || saved.Body["gstinLast4"] != "F1Z5" ||
		saved.Body["accountHolderName"] != "Shoply Media Pvt Ltd" || saved.Body["registeredAddress"] != "12 Test Lane, Siliguri 734001" || saved.Body["updatedByName"] != "Shoply team" {
		t.Fatalf("save: %d %v", saved.Status, saved.Body)
	}
	for _, token := range []string{owner, editor, viewer} {
		got := s.do(http.MethodGet, "/v1/dashboard/payout-profile", token, "")
		if got.Status != http.StatusOK || got.Body["accountNumberLast4"] != "6789" || got.Body["accountNumber"] != nil || got.Body["pan"] != nil {
			t.Fatalf("masked for the team: %d %v", got.Status, got.Body)
		}
	}
	wantError(t, s.do(http.MethodGet, "/v1/dashboard/payout-profile", tokens.otherPublisher, ""), http.StatusNotFound, "NOT_FOUND")
	wantError(t, s.do(http.MethodGet, "/v1/dashboard/payout-profile", tokens.brand, ""), http.StatusForbidden, "FORBIDDEN")

	var stored string
	if err := s.pool.QueryRow(t.Context(), `SELECT encode(account_number_sealed, 'escape') || encode(pan_sealed, 'escape') FROM payout_profiles WHERE publisher_id = $1`, targets.publisherID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(stored, testAccountNumber) || strings.Contains(stored, "ABCDE1234F") {
		t.Fatal("a number is stored in the clear")
	}

	if masked := s.do(http.MethodGet, profilePath, testAdminToken, ""); masked.Status != http.StatusOK || masked.Body["accountNumber"] != nil || masked.Body["accountNumberLast4"] != "6789" {
		t.Fatalf("admin masked: %d %v", masked.Status, masked.Body)
	}
	revealed := s.do(http.MethodPost, profilePath+"/reveal", testAdminToken, "")
	if revealed.Status != http.StatusOK || revealed.Body["accountNumber"] != testAccountNumber || revealed.Body["pan"] != "ABCDE1234F" ||
		revealed.Body["gstin"] != "27ABCDE1234F1Z5" || revealed.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("reveal: %d %v %v", revealed.Status, revealed.Body, revealed.Header)
	}
	wantError(t, s.do(http.MethodPost, profilePath+"/reveal", owner, ""), http.StatusForbidden, "FORBIDDEN")
	wantError(t, s.do(http.MethodPost, "/v1/admin/publishers/pub_missing/payout-profile/reveal", testAdminToken, ""), http.StatusNotFound, "NOT_FOUND")

	notes := itemsOf(t, s.do(http.MethodGet, "/v1/dashboard/notifications", viewer, ""))
	if len(notes) == 0 || notes[0]["kind"] != "payout_details_changed" || strings.Contains(notes[0]["body"].(string), "6789") {
		t.Fatalf("team notifications: %v", notes)
	}
	var toMobtale int
	if err := s.pool.QueryRow(t.Context(), `SELECT count(*) FROM notifications WHERE owner_kind = 'mobtale' AND kind = 'payout_details_changed' AND link = $1`, "/admin/publishers/"+targets.publisherID).Scan(&toMobtale); err != nil || toMobtale != 1 {
		t.Fatalf("Mobtale told %d times, %v", toMobtale, err)
	}
	var audited int
	if err := s.pool.QueryRow(t.Context(), `SELECT count(*) FROM admin_audit_log WHERE route LIKE '%payout-profile/reveal' AND target->>'publisherId' = $1`, targets.publisherID).Scan(&audited); err != nil || audited == 0 {
		t.Fatalf("reveals audited: %d, %v", audited, err)
	}
}
