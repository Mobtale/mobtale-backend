package routes_test

import (
	"net/http"
	"testing"
	"time"
)

func TestAViewerMarksTheirOwnNotificationsRead(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	stamp := time.Now().Format("150405.000000")
	owner := s.signedInMember(targets.publisherID, "owner"+stamp+"@shoply.in", "")
	viewer := s.signedInTeammate(owner, "viewer"+stamp+"@shoply.in", "viewer")

	if read := s.do(http.MethodPost, "/v1/dashboard/notifications/read", viewer, ""); read.Status != http.StatusOK || read.Body["unreadCount"] != 0.0 {
		t.Fatalf("a viewer marks read: %d %v", read.Status, read.Body)
	}
	wantError(t, s.do(http.MethodPost, "/v1/dashboard/apps", viewer, `{"name":"Mine","platform":"web"}`), http.StatusForbidden, "READ_ONLY")
}

func (s *testServer) signedInMember(publisherID, email, teamRole string) string {
	s.t.Helper()
	body := `{"name":"Member","email":"` + email + `","role":"publisher","publisherId":"` + publisherID + `"`
	if teamRole != "" {
		body += `,"teamRole":"` + teamRole + `"`
	}
	invited := s.do(http.MethodPost, "/v1/admin/invites", testAdminToken, body+`}`)
	return s.acceptedSession(email, invited)
}

func (s *testServer) signedInTeammate(owner, email, teamRole string) string {
	s.t.Helper()
	invited := s.do(http.MethodPost, "/v1/dashboard/team/invites", owner, `{"name":"Mate","email":"`+email+`","teamRole":"`+teamRole+`"}`)
	return s.acceptedSession(email, invited)
}

func (s *testServer) acceptedSession(email string, invited testResponse) string {
	s.t.Helper()
	code, _ := invited.Body["inviteCode"].(string)
	accepted := s.do(http.MethodPost, "/v1/auth/accept-invite", "", `{"email":"`+email+`","inviteCode":"`+code+`","password":"a long password"}`)
	token, _ := accepted.Body["sessionToken"].(string)
	if token == "" {
		s.t.Fatalf("accept invite for %s: %d %v", email, accepted.Status, accepted.Body)
	}
	return token
}

func TestAViewerOpensRepliesToAndClosesASupportTicket(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	stamp := time.Now().Format("150405.000000")
	owner := s.signedInMember(targets.publisherID, "owner"+stamp+"@shoply.in", "")
	viewer := s.signedInTeammate(owner, "viewer"+stamp+"@shoply.in", "viewer")

	opened := s.do(http.MethodPost, "/v1/dashboard/support-tickets", viewer, `{"subject":"Payout question","topic":"payments","body":"When is the next payout?"}`)
	ticketID, _ := opened.Body["ticketId"].(string)
	if opened.Status != http.StatusCreated || ticketID == "" {
		t.Fatalf("a viewer opens a ticket: %d %v", opened.Status, opened.Body)
	}
	if replied := s.do(http.MethodPost, "/v1/dashboard/support-tickets/"+ticketID+"/messages", viewer, `{"body":"It's for last week."}`); replied.Status != http.StatusCreated && replied.Status != http.StatusOK {
		t.Fatalf("a viewer replies: %d %v", replied.Status, replied.Body)
	}
	if closed := s.do(http.MethodPost, "/v1/dashboard/support-tickets/"+ticketID+"/close", viewer, ""); closed.Status != http.StatusOK {
		t.Fatalf("a viewer closes: %d %v", closed.Status, closed.Body)
	}
	wantError(t, s.do(http.MethodPost, "/v1/dashboard/apps", viewer, `{"name":"Mine","platform":"web"}`), http.StatusForbidden, "READ_ONLY")
}
