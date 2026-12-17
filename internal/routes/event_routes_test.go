package routes_test

import (
	"net/http"
	"strings"
	"testing"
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
