package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestWithCORSAddsHeadersOnlyForAllowedOrigins(t *testing.T) {
	handler := WithCORS(NewCORSPolicy([]string{"https://gigs.mobtale.com"}, time.Minute), http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	}))
	cases := []struct {
		name       string
		origin     string
		wantOrigin string
	}{
		{"allowed origin", "https://gigs.mobtale.com", "https://gigs.mobtale.com"},
		{"other origin", "https://evil.example", ""},
		{"no origin, as from a server", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/v1/ad-requests", nil)
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusTeapot {
				t.Fatalf("status = %d, want the route's own", rec.Code)
			}
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != tc.wantOrigin {
				t.Fatalf("Allow-Origin = %q, want %q", got, tc.wantOrigin)
			}
			if rec.Header().Get("Vary") != "Origin" {
				t.Fatalf("Vary = %q, want Origin", rec.Header().Get("Vary"))
			}
			if rec.Header().Get("Access-Control-Allow-Credentials") != "" {
				t.Fatal("credentials must never be allowed")
			}
			wantExposed := ""
			if tc.wantOrigin != "" {
				wantExposed = corsExposedHeaders
			}
			if got := rec.Header().Get("Access-Control-Expose-Headers"); got != wantExposed {
				t.Fatalf("Expose-Headers = %q, want %q", got, wantExposed)
			}
		})
	}
}
