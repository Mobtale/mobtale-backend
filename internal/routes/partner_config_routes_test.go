package routes_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	"github.com/Mobtale/mobtale-backend/internal/platform/sdkclient"
)

// testThemeCornerRadius shows a corner radius of 0 is served, not dropped.
var testThemeCornerRadius = 0

// testDeprecatedBelow marks the 1.0.0 that sdkHeaders send as deprecated, so
// the publisher is told in its dashboard, and by webhook when webhooks are on.
var testDeprecatedBelow = sdkclient.Version{Major: 1, Minor: 1}

// partnerConfigTestConfig adds the partner config settings to the routes'
// test configuration.
func partnerConfigTestConfig(cfg config.Config, webhooks config.Webhooks) config.Config {
	cfg.PartnerConfig = config.PartnerConfig{
		CacheTTL: 5 * time.Minute,
		Theme:    config.Theme{Mode: "dark", PrimaryColor: "#FF6600", CornerRadiusPx: &testThemeCornerRadius},
	}
	cfg.Decisioning.UserDailyCompletionCap = 10
	cfg.SDK.MinVersion = testMinSDKVersion
	cfg.SDK.DeprecatedBelow = &testDeprecatedBelow
	cfg.Webhooks = webhooks
	return cfg
}

func (s *testServer) partnerConfig(sessionToken string, headers map[string]string) testResponse {
	s.t.Helper()
	return s.doWithHeaders(http.MethodGet, "/v1/partner/config", sessionToken, "", headers)
}

func TestPartnerConfigServesTheSessionsApp(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	checkout := s.mustCreate("/v1/admin/apps/"+targets.appID+"/placements", `{"name":"Checkout","gigTypes":["video_poll"]}`, "placementId")
	if res := s.do(http.MethodPut, "/v1/admin/publishers/"+targets.publisherID+"/blocked-brands/"+targets.brandID, testAdminToken, ""); res.Status >= 300 {
		t.Fatalf("block brand: %d %v", res.Status, res.Body)
	}

	res := s.partnerConfig(targets.sessionToken, sdkHeaders)
	if res.Status != http.StatusOK || res.Header.Get("Cache-Control") != "private, max-age=300" {
		t.Fatalf("config: %d %v %v", res.Status, res.Header, res.Body)
	}
	b := res.Body
	if b["partnerId"] != targets.publisherID || b["environment"] != "live" || b["minSdkVersion"] != "1.0.0" || b["cacheTtlSeconds"] != float64(300) {
		t.Fatalf("got %v", b)
	}
	credit := b["credit"].(map[string]any)
	if credit["name"] != "Coins" || credit["valuePaise"] != float64(testCreditValuePaise) || credit["iconUrl"] != nil {
		t.Fatalf("credit %v, want Coins worth Rs 1 and no icon", credit)
	}
	theme := b["theme"].(map[string]any)
	if theme["mode"] != "dark" || theme["primaryColor"] != "#FF6600" || theme["cornerRadiusPx"] != float64(0) || theme["textColor"] != nil {
		t.Fatalf("theme %v, want dark, orange, square corners and the SDK's own text color", theme)
	}
	if caps := b["caps"].(map[string]any); caps["dailyCompletions"] != float64(10) {
		t.Fatalf("caps %v", caps)
	}
	placements := b["placements"].([]any)
	if len(placements) != 2 || placements[0].(map[string]any)["placementId"] != targets.placementID || placements[1].(map[string]any)["placementId"] != checkout {
		t.Fatalf("placements %v, want this app's Earn tab then Checkout and not the other app's", placements)
	}
	if first := placements[0].(map[string]any); first["name"] != "Earn tab" || first["gigTypes"].([]any)[0] != "video_poll" {
		t.Fatalf("first placement %v", first)
	}
	blocked := b["blockedBrandIds"].([]any)
	if len(blocked) != 1 || blocked[0] != targets.brandID {
		t.Fatalf("blockedBrandIds %v, want the blocked brand", blocked)
	}
}

func TestPartnerConfigNeedsASessionAndCurrentSDK(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()

	wantError(t, s.partnerConfig("", sdkHeaders), http.StatusUnauthorized, "SESSION_EXPIRED")
	wantError(t, s.partnerConfig(targets.secret, sdkHeaders), http.StatusUnauthorized, "SESSION_EXPIRED")
	wantError(t, s.partnerConfig(targets.sessionToken, nil), http.StatusBadRequest, "INVALID_REQUEST")

	old := map[string]string{sdkclient.HeaderVersion: "0.9.0", sdkclient.HeaderPlatform: "android", sdkclient.HeaderDeviceID: "device-1"}
	wantError(t, s.partnerConfig(targets.sessionToken, old), http.StatusUpgradeRequired, "SDK_VERSION_UNSUPPORTED")
}
