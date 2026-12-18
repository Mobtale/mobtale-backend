package routes

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	decisioningservices "github.com/Mobtale/mobtale-backend/internal/decisioning/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
	verificationservices "github.com/Mobtale/mobtale-backend/internal/verification/services"
)

const testGigUIOrigin = "https://gigs.mobtale.com"

// Preflights touch no service, so the routes are built without a database.
func buildForPreflight(t *testing.T) http.Handler {
	t.Helper()
	return Build(slog.New(slog.NewTextHandler(io.Discard, nil)), Dependencies{
		AdminToken:   "test-admin-token",
		Decisioning:  &decisioningservices.Decisioning{},
		Verification: &verificationservices.Verification{},
		CORS:         httpx.NewCORSPolicy([]string{testGigUIOrigin}, time.Minute),
	})
}

func preflight(handler http.Handler, method, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodOptions, path, nil)
	req.Header.Set("Origin", testGigUIOrigin)
	req.Header.Set("Access-Control-Request-Method", method)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestBuildAnswersPreflightsForTheGigUIRoutes(t *testing.T) {
	handler := buildForPreflight(t)
	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "/v1/partner/config"},
		{http.MethodPost, "/v1/ad-requests"},
		{http.MethodPost, "/v1/engagement-sessions"},
		{http.MethodPost, "/v1/engagements/eng_1/complete"},
		{http.MethodGet, "/v1/credits/balance"},
		{http.MethodGet, "/v1/credits/transactions"},
		{http.MethodPost, "/v1/events:batch"},
	} {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			rec := preflight(handler, route.method, route.path)
			if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != testGigUIOrigin {
				t.Fatalf("status %d, Allow-Origin %q", rec.Code, rec.Header().Get("Access-Control-Allow-Origin"))
			}
		})
	}
}

// The partner secret and admin tokens are server-to-server; no browser may call these.
func TestBuildRefusesPreflightsForServerOnlyRoutes(t *testing.T) {
	handler := buildForPreflight(t)
	for _, route := range []struct{ method, path string }{
		{http.MethodPost, "/v1/sdk/sessions"},
		{http.MethodGet, "/v1/partner/me"},
		{http.MethodPost, "/v1/redemptions"},
		{http.MethodPost, "/v1/redemptions/red_1/confirm"},
		{http.MethodPost, "/v1/admin/campaigns"},
		{http.MethodGet, "/v1/dashboard/me"},
	} {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			rec := preflight(handler, route.method, route.path)
			if rec.Code == http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != "" {
				t.Fatalf("status %d, Allow-Origin %q: a browser was let in", rec.Code, rec.Header().Get("Access-Control-Allow-Origin"))
			}
		})
	}
}
