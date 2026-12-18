package pilot

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	webhookmodels "github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

const (
	testAdminToken    = "admin-token"
	testPartnerSecret = "sk_live_test"
	testSessionToken  = "sess_test"
	testSigningSecret = "whsec_test"
	testRunID         = "abc123"
)

var testSettings = config.Pilot{
	WebhookURL:      "http://127.0.0.1:1/webhooks",
	RequestTimeout:  2 * time.Second,
	WaitTimeout:     2 * time.Second,
	PollInterval:    5 * time.Millisecond,
	VideoDuration:   time.Millisecond,
	CreativeBaseURL: "https://cdn.example.com/pilot",
	PricePaise:      1000,
	RewardCredits:   5,
	FundPaise:       50000,
	RedeemCredits:   3,
}

// fakeAPI answers the pilot's calls the way the real API does and sends the
// webhooks the worker would. A test swaps one route's answer with override.
type fakeAPI struct {
	t         *testing.T
	receiver  *WebhookReceiver
	mux       *http.ServeMux
	mu        sync.Mutex
	overrides map[string]http.HandlerFunc
	bodies    map[string]map[string]any

	earned, reserved, spent int64
	eventBatches            int
	paidOut                 int64
}

func newFakeAPI(t *testing.T, receiver *WebhookReceiver) *fakeAPI {
	f := &fakeAPI{t: t, receiver: receiver, mux: http.NewServeMux(), overrides: map[string]http.HandlerFunc{}, bodies: map[string]map[string]any{}}
	f.route("POST /v1/admin/brands", testAdminToken, http.StatusCreated, func(map[string]any) any { return map[string]any{"brandId": "brd_1"} })
	f.route("POST /v1/admin/publishers", testAdminToken, http.StatusCreated, func(map[string]any) any { return map[string]any{"publisherId": "pub_1"} })
	f.route("POST /v1/admin/publishers/pub_1/apps", testAdminToken, http.StatusCreated, func(map[string]any) any { return map[string]any{"appId": "app_1"} })
	f.route("POST /v1/admin/apps/app_1/placements", testAdminToken, http.StatusCreated, func(map[string]any) any { return map[string]any{"placementId": "plc_1"} })
	f.route("POST /v1/admin/apps/app_1/api-credentials", testAdminToken, http.StatusCreated, func(map[string]any) any { return map[string]any{"secret": testPartnerSecret} })
	f.route("POST /v1/admin/campaigns", testAdminToken, http.StatusCreated, func(map[string]any) any { return map[string]any{"campaignId": "cmp_1"} })
	f.route("POST /v1/admin/campaigns/cmp_1/fund", testAdminToken, http.StatusOK, func(map[string]any) any { return map[string]any{"status": "draft"} })
	f.route("POST /v1/admin/campaigns/cmp_1/approve", testAdminToken, http.StatusOK, func(map[string]any) any { return map[string]any{"status": "active"} })
	f.route("PUT /v1/partner/webhook-endpoint", testPartnerSecret, http.StatusOK, func(map[string]any) any { return map[string]any{"signingSecret": testSigningSecret} })
	f.route("POST /v1/sdk/sessions", testPartnerSecret, http.StatusCreated, func(map[string]any) any { return map[string]any{"sessionToken": testSessionToken} })
	f.route("GET /v1/partner/config", testSessionToken, http.StatusOK, func(map[string]any) any { return map[string]any{"credit": map[string]any{"valuePaise": 100}} })
	f.route("POST /v1/ad-requests", testSessionToken, http.StatusOK, func(map[string]any) any {
		return map[string]any{"gigs": []any{map[string]any{"deliveryId": "dlv_1", "poll": map[string]any{"options": []any{map[string]any{"optionId": "opt_1"}}}}}}
	})
	f.route("POST /v1/engagement-sessions", testSessionToken, http.StatusCreated, func(map[string]any) any {
		return map[string]any{"engagementId": "eng_1", "startToken": "st_1"}
	})
	f.route("POST /v1/engagements/eng_1/complete", testSessionToken, http.StatusOK, func(map[string]any) any {
		f.earned = testSettings.RewardCredits
		f.sendWebhook("evt_1", webhookmodels.EventEngagementVerified, map[string]any{"engagementId": "eng_1"})
		f.sendWebhook("evt_2", webhookmodels.EventCreditsIssued, map[string]any{"engagementId": "eng_1"})
		return map[string]any{"status": "verified", "creditsEarned": f.earned}
	})
	f.route("GET /v1/credits/balance", testPartnerSecret, http.StatusOK, func(map[string]any) any {
		balance := f.earned - f.spent
		return map[string]any{"balanceCredits": balance, "reservedCredits": f.reserved, "availableCredits": balance - f.reserved}
	})
	f.route("GET /v1/credits/transactions", testPartnerSecret, http.StatusOK, func(map[string]any) any {
		return map[string]any{"items": []any{map[string]any{"type": "earned", "amountCredits": f.earned}}}
	})
	f.route("POST /v1/events:batch", testSessionToken, http.StatusAccepted, func(map[string]any) any {
		f.eventBatches++
		if f.eventBatches == 1 {
			return map[string]any{"accepted": 2, "duplicates": 0}
		}
		return map[string]any{"accepted": 0, "duplicates": 2}
	})
	f.route("POST /v1/redemptions", testPartnerSecret, http.StatusCreated, func(body map[string]any) any {
		f.reserved = int64(body["amountCredits"].(float64))
		return map[string]any{"redemptionId": "rdm_1", "status": "reserved", "amountPaise": f.reserved * 100}
	})
	f.route("POST /v1/redemptions/rdm_1/confirm", testPartnerSecret, http.StatusOK, func(map[string]any) any {
		f.spent, f.reserved = f.reserved, 0
		f.sendWebhook("evt_3", webhookmodels.EventCreditsRedeemed, map[string]any{"redemptionId": "rdm_1"})
		return map[string]any{"status": "confirmed"}
	})
	f.route("POST /v1/admin/campaigns/cmp_1/end", testAdminToken, http.StatusOK, func(map[string]any) any {
		f.sendWebhook("evt_4", webhookmodels.EventCampaignPaused, map[string]any{"campaignId": "cmp_1", "status": "ended"})
		return map[string]any{"status": "ended"}
	})
	f.route("GET /v1/admin/publishers/pub_1/payable", testAdminToken, http.StatusOK, func(map[string]any) any {
		redeemed, share := f.spent*100, int64(250)
		if f.paidOut > 0 {
			redeemed, share = 0, 0
		}
		return map[string]any{"owedPaise": redeemed + share, "redeemedPaise": redeemed, "revenueSharePaise": share, "paidOutPaise": f.paidOut}
	})
	f.route("POST /v1/admin/publishers/pub_1/payouts", testAdminToken, http.StatusCreated, func(body map[string]any) any {
		f.paidOut = int64(body["amountPaise"].(float64))
		return map[string]any{"payoutId": "pay_1"}
	})
	f.route("GET /v1/admin/reports/events", testAdminToken, http.StatusOK, func(map[string]any) any {
		return map[string]any{"rows": []any{map[string]any{"name": "gig_impression", "events": 1}, map[string]any{"name": "gig_completed", "events": 1}}}
	})
	return f
}

// route answers pattern with status and answer's JSON when the bearer
// matches, and keeps the last body sent to it.
func (f *fakeAPI) route(pattern, bearer string, status int, answer func(body map[string]any) any) {
	f.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		override := f.overrides[pattern]
		f.mu.Unlock()
		if override != nil {
			override(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer "+bearer {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var body map[string]any
		if raw, _ := io.ReadAll(r.Body); len(raw) > 0 {
			if err := json.Unmarshal(raw, &body); err != nil {
				f.t.Errorf("%s: body is not JSON: %v", pattern, err)
			}
		}
		f.mu.Lock()
		f.bodies[pattern] = body
		out := answer(body)
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(out)
	})
}

func (f *fakeAPI) override(pattern string, h http.HandlerFunc) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.overrides[pattern] = h
}

func (f *fakeAPI) body(pattern string) map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.bodies[pattern]
}

func (f *fakeAPI) sendWebhook(eventID, eventType string, data map[string]any) {
	f.receiver.ServeHTTP(httptest.NewRecorder(), signedWebhook(f.t, testSigningSecret, eventID, eventType, data))
}

func signedWebhook(t *testing.T, secret, eventID, eventType string, data map[string]any) *http.Request {
	t.Helper()
	body, err := json.Marshal(map[string]any{"eventId": eventID, "type": eventType, "createdAt": "2026-12-18T00:00:00Z", "data": data})
	if err != nil {
		t.Fatal(err)
	}
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	req := httptest.NewRequest(http.MethodPost, "/webhooks", bytesReader(body))
	req.Header.Set(webhookmodels.HeaderEventID, eventID)
	req.Header.Set(webhookmodels.HeaderTimestamp, timestamp)
	req.Header.Set(webhookmodels.HeaderSignature, testSignature(secret, timestamp, body))
	return req
}

func statusAnswer(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = fmt.Fprint(w, body)
	}
}

// newTestRun runs against a fresh fakeAPI and receiver.
func newTestRun(t *testing.T) (*Run, *fakeAPI) {
	t.Helper()
	receiver := NewWebhookReceiver()
	api := newFakeAPI(t, receiver)
	server := httptest.NewServer(api.mux)
	t.Cleanup(server.Close)
	client := NewClient(server.URL, testSettings.RequestTimeout)
	run := NewRun(testSettings, testAdminToken, "1.0.0", time.UTC, client, receiver, testRunID, time.Now)
	return run, api
}

func discardLog() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// afterGig is a run whose gig is complete, as PlayGig leaves it.
func afterGig(t *testing.T) (*Run, *fakeAPI) {
	t.Helper()
	run, api := newTestRun(t)
	run.secret, run.placementID, run.campaignID, run.publisherID = testPartnerSecret, "plc_1", "cmp_1", "pub_1"
	run.webhooks.SetSigningSecret(testSigningSecret)
	if err := run.PlayGig(context.Background()); err != nil {
		t.Fatal(err)
	}
	return run, api
}
