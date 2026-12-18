package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func TestHandleForBrowserAddsPreflightOnlyWhenOriginsAreSet(t *testing.T) {
	route := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusAccepted) })
	cases := []struct {
		name            string
		policy          httpx.CORSPolicy
		wantPreflight   int
		wantRouteOrigin string
	}{
		{"origins set", httpx.NewCORSPolicy([]string{"https://gigs.mobtale.com"}, time.Minute), http.StatusNoContent, "https://gigs.mobtale.com"},
		{"no origins", httpx.CORSPolicy{}, http.StatusMethodNotAllowed, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux := http.NewServeMux()
			handleForBrowser(mux, tc.policy, "POST /v1/engagements/{engagementId}/complete", route)

			preflight := httptest.NewRequest(http.MethodOptions, "/v1/engagements/eng_1/complete", nil)
			preflight.Header.Set("Origin", "https://gigs.mobtale.com")
			preflight.Header.Set("Access-Control-Request-Method", http.MethodPost)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, preflight)
			if rec.Code != tc.wantPreflight {
				t.Fatalf("preflight status = %d, want %d", rec.Code, tc.wantPreflight)
			}

			call := httptest.NewRequest(http.MethodPost, "/v1/engagements/eng_1/complete", nil)
			call.Header.Set("Origin", "https://gigs.mobtale.com")
			rec = httptest.NewRecorder()
			mux.ServeHTTP(rec, call)
			if rec.Code != http.StatusAccepted {
				t.Fatalf("route status = %d, want the route's own", rec.Code)
			}
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != tc.wantRouteOrigin {
				t.Fatalf("Allow-Origin = %q, want %q", got, tc.wantRouteOrigin)
			}
		})
	}
}
