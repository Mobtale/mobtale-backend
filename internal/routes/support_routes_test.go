package routes_test

import (
	"net/http"
	"testing"
)

func TestAPublisherAndMobtaleWorkASupportTicket(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	tokens := s.mustDashboardTokens(targets)

	opened := s.do(http.MethodPost, "/v1/dashboard/support-tickets", tokens.publisher, `{"subject":"No gigs on iOS","topic":"integration","body":"Ad requests return nothing since Monday."}`)
	if opened.Status != http.StatusCreated || opened.Body["status"] != "open" || opened.Body["ownerId"] != targets.publisherID || len(opened.Body["messages"].([]any)) != 1 {
		t.Fatalf("open: %d %v", opened.Status, opened.Body)
	}
	ticketID := opened.Body["ticketId"].(string)
	path := "/v1/dashboard/support-tickets/" + ticketID

	adminNotes := itemsOf(t, s.do(http.MethodGet, "/v1/dashboard/notifications", testAdminToken, ""))
	if len(adminNotes) == 0 || adminNotes[0]["kind"] != "support_ticket" || adminNotes[0]["link"] != "/admin/support/"+ticketID {
		t.Fatalf("Mobtale's notifications: %v", adminNotes)
	}

	answered := s.do(http.MethodPost, path+"/messages", testAdminToken, `{"body":"Your Earn tab placement is paused. Resume it under Configuration."}`)
	messages := answered.Body["messages"].([]any)
	if answered.Status != http.StatusCreated || answered.Body["status"] != "answered" || len(messages) != 2 || messages[1].(map[string]any)["fromMobtale"] != true {
		t.Fatalf("Mobtale's reply: %d %v", answered.Status, answered.Body)
	}
	notes := itemsOf(t, s.do(http.MethodGet, "/v1/dashboard/notifications", tokens.publisher, ""))
	if len(notes) != 1 || notes[0]["kind"] != "support_reply" || notes[0]["link"] != "/publisher/support/"+ticketID {
		t.Fatalf("the publisher's notifications: %v", notes)
	}

	if closed := s.do(http.MethodPost, path+"/close", tokens.publisher, ""); closed.Status != http.StatusOK || closed.Body["status"] != "closed" {
		t.Fatalf("close: %d %v", closed.Status, closed.Body)
	}
	listed := itemsOf(t, s.do(http.MethodGet, "/v1/dashboard/support-tickets?status=closed", tokens.publisher, ""))
	if len(listed) != 1 || listed[0]["ticketId"] != ticketID {
		t.Fatalf("closed tickets: %v", listed)
	}
	if read := s.do(http.MethodGet, path, testAdminToken, ""); read.Status != http.StatusOK || len(read.Body["messages"].([]any)) != 2 {
		t.Fatalf("Mobtale reads: %d %v", read.Status, read.Body)
	}

	if others := itemsOf(t, s.do(http.MethodGet, "/v1/dashboard/support-tickets", tokens.otherPublisher, "")); len(others) != 0 {
		t.Fatalf("another publisher lists %v", others)
	}
	wantError(t, s.do(http.MethodGet, path, tokens.otherPublisher, ""), http.StatusNotFound, "NOT_FOUND")
	wantError(t, s.do(http.MethodPost, path+"/messages", tokens.brand, `{"body":"hi"}`), http.StatusNotFound, "NOT_FOUND")
	wantError(t, s.do(http.MethodPost, path+"/close", tokens.otherPublisher, ""), http.StatusNotFound, "NOT_FOUND")
	wantError(t, s.do(http.MethodPost, "/v1/dashboard/support-tickets", testAdminToken, `{"subject":"s","topic":"other","body":"b"}`), http.StatusForbidden, "FORBIDDEN")
	wantError(t, s.do(http.MethodPost, "/v1/dashboard/support-tickets", tokens.brand, `{"subject":"s","topic":"billing","body":"b"}`), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.do(http.MethodGet, "/v1/dashboard/support-tickets?status=pending", tokens.brand, ""), http.StatusBadRequest, "INVALID_REQUEST")
}
