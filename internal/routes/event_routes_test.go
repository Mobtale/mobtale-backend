package routes_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
)

func (s *testServer) sendEvents(sessionToken, rawBody string) testResponse {
	s.t.Helper()
	return s.doWithHeaders(http.MethodPost, "/v1/events:batch", sessionToken, rawBody, sdkHeaders)
}

func TestEventBatchIsAcceptedOnceAndResendsCountAsDuplicates(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	s.mustServingCampaign(targets.brandID, targets.placementID, 1000, 4)
	ad := s.adRequest(targets.sessionToken, `{"placementId":"`+targets.placementID+`"}`)
	if ad.Status != http.StatusOK {
		t.Fatalf("ad request: %d %v", ad.Status, ad.Body)
	}
	deliveryID := ad.Body["gigs"].([]any)[0].(map[string]any)["deliveryId"].(string)
	body := `{"events":[
		{"eventId":"e-1","sequence":1,"name":"gig_impression","occurredAt":"2026-12-17T12:00:00Z","deliveryId":"` + deliveryID + `"},
		{"eventId":"e-2","sequence":2,"name":"gig_progress","occurredAt":"2026-12-17T12:00:05Z","deliveryId":"` + deliveryID + `","properties":{"progressPct":50}}
	]}`

	first := s.sendEvents(targets.sessionToken, body)
	if first.Status != http.StatusAccepted || first.Body["accepted"] != 2.0 || first.Body["duplicates"] != 0.0 {
		t.Fatalf("first send: %d %v", first.Status, first.Body)
	}
	again := s.sendEvents(targets.sessionToken, body)
	if again.Status != http.StatusAccepted || again.Body["accepted"] != 0.0 || again.Body["duplicates"] != 2.0 {
		t.Fatalf("resend: %d %v", again.Status, again.Body)
	}
}

func TestEventBatchRejectsBadInputWithContractErrors(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	cases := map[string]string{
		"unknown event":     `{"events":[{"eventId":"e-1","sequence":1,"name":"credits_granted","occurredAt":"2026-12-17T12:00:00Z"}]}`,
		"no sequence":       `{"events":[{"eventId":"e-1","name":"gig_opened","occurredAt":"2026-12-17T12:00:00Z"}]}`,
		"nested properties": `{"events":[{"eventId":"e-1","sequence":1,"name":"gig_opened","occurredAt":"2026-12-17T12:00:00Z","properties":{"user":{"phone":"x"}}}]}`,
		"empty batch":       `{"events":[]}`,
		"unknown field":     `{"events":[{"eventId":"e-1","sequence":1,"name":"gig_opened","occurredAt":"2026-12-17T12:00:00Z","credits":100}]}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			res := s.sendEvents(targets.sessionToken, body)
			if res.Status != http.StatusBadRequest || res.Body["code"] != "INVALID_REQUEST" {
				t.Fatalf("got %d %v", res.Status, res.Body)
			}
		})
	}
	res := s.sendEvents(targets.sessionToken, cases["unknown event"])
	if msg, _ := res.Body["message"].(string); !strings.HasPrefix(msg, "events[0]:") {
		t.Fatalf("message %q should name the event", msg)
	}
	if res := s.sendEvents("not-a-session", cases["empty batch"]); res.Status != http.StatusUnauthorized {
		t.Fatalf("without a session: %d %v", res.Status, res.Body)
	}
}

func TestEventBatchesPastTheLimitAreRefusedWithRetryAfter(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	batch := func(from int) string {
		var events []string
		for seq := from; seq < from+3; seq++ {
			events = append(events, `{"eventId":"e","sequence":`+string(rune('0'+seq))+`,"name":"gig_progress","occurredAt":"2026-12-17T12:00:00Z"}`)
		}
		return `{"events":[` + strings.Join(events, ",") + `]}`
	}
	if res := s.sendEvents(targets.sessionToken, batch(0)); res.Status != http.StatusAccepted {
		t.Fatalf("first batch: %d %v", res.Status, res.Body)
	}
	res := s.sendEvents(targets.sessionToken, batch(3))
	if res.Status != http.StatusTooManyRequests || res.Body["code"] != "RATE_LIMITED" || res.Header.Get("Retry-After") == "" {
		t.Fatalf("past %d events: %d %v %v", testEventLimit, res.Status, res.Header, res.Body)
	}
}

func TestEventSummariesShowWhatTheWorkerRolledUp(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	s.mustServingCampaign(targets.brandID, targets.placementID, 1000, 4)
	ad := s.adRequest(targets.sessionToken, `{"placementId":"`+targets.placementID+`"}`)
	if ad.Status != http.StatusOK {
		t.Fatalf("ad request: %d %v", ad.Status, ad.Body)
	}
	deliveryID := ad.Body["gigs"].([]any)[0].(map[string]any)["deliveryId"].(string)
	sent := s.sendEvents(targets.sessionToken, `{"events":[
		{"eventId":"e-1","sequence":1,"name":"sdk_initialized","occurredAt":"2026-12-17T12:00:00Z"},
		{"eventId":"e-2","sequence":2,"name":"gig_impression","occurredAt":"2026-12-17T12:00:01Z","deliveryId":"`+deliveryID+`"}
	]}`)
	if sent.Status != http.StatusAccepted {
		t.Fatalf("send events: %d %v", sent.Status, sent.Body)
	}
	if _, err := s.events.RollUpEvents(context.Background(), time.Now(), time.Hour); err != nil {
		t.Fatal(err)
	}

	today := time.Now().UTC().Format("2006-01-02")
	res := s.do(http.MethodGet, "/v1/admin/reports/events?from="+today+"&to="+today+"&publisherId="+targets.publisherID, testAdminToken, "")
	if res.Status != http.StatusOK {
		t.Fatalf("summaries: %d %v", res.Status, res.Body)
	}
	rows := res.Body["rows"].([]any)
	if len(rows) != 2 {
		t.Fatalf("got %d rows %v, want sdk_initialized and gig_impression", len(rows), rows)
	}
	first, second := rows[0].(map[string]any), rows[1].(map[string]any)
	if first["name"] != "sdk_initialized" || first["campaignId"] != nil || first["events"] != 1.0 {
		t.Errorf("first row %v, want sdk_initialized with no campaign", first)
	}
	if second["name"] != "gig_impression" || second["campaignId"] == nil || second["users"] != 1.0 || second["sessions"] != 1.0 {
		t.Errorf("second row %v, want gig_impression for the campaign", second)
	}

	tooLong := time.Now().UTC().AddDate(0, 0, -testSummaryMaxDays).Format("2006-01-02")
	for name, query := range map[string]string{
		"range too long":  "from=" + tooLong + "&to=" + today,
		"not a date":      "from=yesterday&to=" + today,
		"backwards":       "from=" + today + "&to=2020-01-01",
		"bad environment": "from=" + today + "&to=" + today + "&environment=prod",
	} {
		if res := s.do(http.MethodGet, "/v1/admin/reports/events?"+query, testAdminToken, ""); res.Status != http.StatusBadRequest {
			t.Errorf("%s: got %d %v", name, res.Status, res.Body)
		}
	}
	if res := s.do(http.MethodGet, "/v1/admin/reports/events?from="+today+"&to="+today, "wrong-token", ""); res.Status != http.StatusUnauthorized {
		t.Errorf("without the admin token: %d %v", res.Status, res.Body)
	}
}
