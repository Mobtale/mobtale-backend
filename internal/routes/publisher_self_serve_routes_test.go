package routes_test

import (
	"net/http"
	"testing"
)

func TestPublisherAddsAppsPlacementsAndKeysAndPausesAPlacement(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	tokens := s.mustDashboardTokens(targets)
	s.mustServingCampaign(targets.brandID, targets.placementID, 1000, 4)

	app := s.do(http.MethodPost, "/v1/dashboard/apps", tokens.publisher, `{"name":"Shoply Web","platform":"web"}`)
	if app.Status != http.StatusCreated || app.Body["publisherId"] != targets.publisherID {
		t.Fatalf("create app: %d %v", app.Status, app.Body)
	}
	appID := app.Body["appId"].(string)
	placement := s.do(http.MethodPost, "/v1/dashboard/apps/"+appID+"/placements", tokens.publisher, `{"name":"Home banner","gigTypes":["video_poll"]}`)
	if placement.Status != http.StatusCreated || placement.Body["appId"] != appID {
		t.Fatalf("create placement: %d %v", placement.Status, placement.Body)
	}
	if apps := itemsOf(t, s.do(http.MethodGet, "/v1/dashboard/apps", tokens.publisher, "")); len(apps) != 3 {
		t.Fatalf("apps after adding one: %v", apps)
	}

	paused := s.do(http.MethodPost, "/v1/dashboard/placements/"+targets.placementID+"/pause", tokens.publisher, "")
	if paused.Status != http.StatusOK || paused.Body["pausedAt"] == nil {
		t.Fatalf("pause: %d %v", paused.Status, paused.Body)
	}
	ad := s.adRequest(targets.sessionToken, `{"placementId":"`+targets.placementID+`"}`)
	if gigs, _ := ad.Body["gigs"].([]any); ad.Status != http.StatusOK || len(gigs) != 0 {
		t.Fatalf("a paused placement still got gigs: %d %v", ad.Status, ad.Body)
	}
	resumed := s.do(http.MethodPost, "/v1/dashboard/placements/"+targets.placementID+"/resume", tokens.publisher, "")
	if _, still := resumed.Body["pausedAt"]; resumed.Status != http.StatusOK || still {
		t.Fatalf("resume: %d %v", resumed.Status, resumed.Body)
	}
	again := s.adRequest(targets.sessionToken, `{"placementId":"`+targets.placementID+`"}`)
	if gigs, _ := again.Body["gigs"].([]any); len(gigs) != 1 {
		t.Fatalf("a resumed placement got no gigs: %d %v", again.Status, again.Body)
	}

	issued := s.do(http.MethodPost, "/v1/dashboard/apps/"+appID+"/api-credentials", tokens.publisher, `{"environment":"sandbox"}`)
	if issued.Status != http.StatusCreated || issued.Body["secret"] == nil {
		t.Fatalf("issue key: %d %v", issued.Status, issued.Body)
	}
	credentialID := issued.Body["credentialId"].(string)
	keys := itemsOf(t, s.do(http.MethodGet, "/v1/dashboard/apps/"+appID+"/api-credentials", tokens.publisher, ""))
	if len(keys) != 1 || keys[0]["credentialId"] != credentialID || keys[0]["secret"] != nil {
		t.Fatalf("keys: %v", keys)
	}
	if revoked := s.do(http.MethodPost, "/v1/dashboard/api-credentials/"+credentialID+"/revoke", tokens.publisher, ""); revoked.Status != http.StatusOK || revoked.Body["revokedAt"] == nil {
		t.Fatalf("revoke: %d %v", revoked.Status, revoked.Body)
	}
	if session := s.do(http.MethodPost, "/v1/sdk/sessions", issued.Body["secret"].(string), `{"partnerUserRef":"user-42"}`); session.Status == http.StatusCreated {
		t.Fatalf("a revoked key still opens sessions: %v", session.Body)
	}

	other := tokens.otherPublisher
	wantError(t, s.do(http.MethodPost, "/v1/dashboard/apps/"+appID+"/placements", other, `{"name":"Mine","gigTypes":["video_poll"]}`), http.StatusNotFound, "NOT_FOUND")
	wantError(t, s.do(http.MethodPost, "/v1/dashboard/placements/"+targets.placementID+"/pause", other, ""), http.StatusNotFound, "NOT_FOUND")
	wantError(t, s.do(http.MethodGet, "/v1/dashboard/apps/"+appID+"/api-credentials", other, ""), http.StatusNotFound, "NOT_FOUND")
	wantError(t, s.do(http.MethodPost, "/v1/dashboard/apps/"+appID+"/api-credentials", other, `{"environment":"live"}`), http.StatusNotFound, "NOT_FOUND")
	wantError(t, s.do(http.MethodPost, "/v1/dashboard/api-credentials/"+credentialID+"/revoke", other, ""), http.StatusNotFound, "NOT_FOUND")
	wantError(t, s.do(http.MethodPost, "/v1/dashboard/apps", tokens.publisher, `{"name":"","platform":"web"}`), http.StatusBadRequest, "INVALID_REQUEST")
	for _, token := range []string{tokens.brand, testAdminToken} {
		wantError(t, s.do(http.MethodPost, "/v1/dashboard/apps", token, `{"name":"X","platform":"web"}`), http.StatusForbidden, "FORBIDDEN")
		wantError(t, s.do(http.MethodPost, "/v1/dashboard/placements/"+targets.placementID+"/pause", token, ""), http.StatusForbidden, "FORBIDDEN")
	}
}
