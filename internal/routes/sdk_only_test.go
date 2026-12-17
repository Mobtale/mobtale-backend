package routes

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/platform/sdkclient"
	sessionhandlers "github.com/Mobtale/mobtale-backend/internal/session/handlers"
	sessionmodels "github.com/Mobtale/mobtale-backend/internal/session/models"
	sessionservices "github.com/Mobtale/mobtale-backend/internal/session/services"
)

// The version check runs before the session check, so an old SDK hears
// "update" rather than "get a new session".
func TestSDKOnlyChecksTheSDKBeforeTheSession(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	services := sessionservices.NewSessions(nil, sessionmodels.Settings{})
	sessions := sessionhandlers.NewSessions(services, log, 1<<10, nil)
	reached := false
	handler := sdkOnly(sdkclient.Version{Major: 2}, sessions, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		reached = true
	}))

	cases := []struct {
		name       string
		version    string
		wantStatus int
		wantCode   string
	}{
		{"missing SDK headers", "", http.StatusBadRequest, "INVALID_REQUEST"},
		{"SDK below the minimum", "1.9.9", http.StatusUpgradeRequired, "SDK_VERSION_UNSUPPORTED"},
		{"supported SDK without a session token", "2.0.0", http.StatusUnauthorized, "SESSION_EXPIRED"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/v1/partner/config", nil)
			if tc.version != "" {
				req.Header.Set(sdkclient.HeaderVersion, tc.version)
				req.Header.Set(sdkclient.HeaderPlatform, "android")
				req.Header.Set(sdkclient.HeaderDeviceID, "device-1")
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			var body struct {
				Code string `json:"code"`
			}
			_ = json.Unmarshal(rec.Body.Bytes(), &body)
			if rec.Code != tc.wantStatus || body.Code != tc.wantCode {
				t.Fatalf("got %d %q, want %d %q", rec.Code, body.Code, tc.wantStatus, tc.wantCode)
			}
		})
	}
	if reached {
		t.Fatal("the route ran without a session")
	}
}
