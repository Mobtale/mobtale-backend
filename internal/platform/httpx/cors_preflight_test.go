package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCORSPreflight(t *testing.T) {
	handler := CORSPreflight(NewCORSPolicy([]string{"https://gigs.mobtale.com"}, 10*time.Minute), http.MethodPost)
	cases := []struct {
		name       string
		origin     string
		method     string
		wantStatus int
	}{
		{"allowed origin and method", "https://gigs.mobtale.com", http.MethodPost, http.StatusNoContent},
		{"other method", "https://gigs.mobtale.com", http.MethodDelete, http.StatusForbidden},
		{"other origin", "https://evil.example", http.MethodPost, http.StatusForbidden},
		{"no origin", "", http.MethodPost, http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodOptions, "/v1/ad-requests", nil)
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			req.Header.Set("Access-Control-Request-Method", tc.method)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			allowOrigin := rec.Header().Get("Access-Control-Allow-Origin")
			if tc.wantStatus != http.StatusNoContent {
				if allowOrigin != "" {
					t.Fatalf("refused preflight carried Allow-Origin %q", allowOrigin)
				}
				return
			}
			want := map[string]string{
				"Access-Control-Allow-Origin":  "https://gigs.mobtale.com",
				"Access-Control-Allow-Methods": "POST",
				"Access-Control-Allow-Headers": corsAllowedRequestHeaders,
				"Access-Control-Max-Age":       "600",
			}
			for key, value := range want {
				if got := rec.Header().Get(key); got != value {
					t.Errorf("%s = %q, want %q", key, got, value)
				}
			}
		})
	}
}
