package routes_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAdminSetsUpPartnerWhoseSecretWorksUntilRevoked(t *testing.T) {
	s := newTestServer(t, testAdminToken)

	s.mustCreate("/v1/admin/brands", `{"name":"Acme Foods"}`, "brandId")
	publisherID := s.mustCreate("/v1/admin/publishers", `{"name":"Shoply"}`, "publisherId")
	appID := s.mustCreate("/v1/admin/publishers/"+publisherID+"/apps", `{"name":"Shoply Android","platform":"android"}`, "appId")
	s.mustCreate("/v1/admin/apps/"+appID+"/placements", `{"name":"Earn tab","gigTypes":["video_poll"]}`, "placementId")

	issued := s.do(http.MethodPost, "/v1/admin/apps/"+appID+"/api-credentials", testAdminToken, `{"environment":"sandbox"}`)
	if issued.Status != http.StatusCreated || issued.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("issue: %d %v %v", issued.Status, issued.Header, issued.Body)
	}
	secret := issued.Body["secret"].(string)
	credentialID := issued.Body["credentialId"].(string)
	if !strings.HasPrefix(secret, issued.Body["secretPrefix"].(string)) {
		t.Fatalf("secretPrefix %v does not start the secret", issued.Body["secretPrefix"])
	}

	me := s.do(http.MethodGet, "/v1/partner/me", secret, "")
	if me.Status != http.StatusOK || me.Body["publisherId"] != publisherID || me.Body["appId"] != appID ||
		me.Body["environment"] != "sandbox" || me.Body["credentialId"] != credentialID {
		t.Fatalf("me: %d %v", me.Status, me.Body)
	}

	revoked := s.do(http.MethodPost, "/v1/admin/api-credentials/"+credentialID+"/revoke", testAdminToken, "")
	if revoked.Status != http.StatusOK || revoked.Body["revokedAt"] == nil {
		t.Fatalf("revoke: %d %v", revoked.Status, revoked.Body)
	}
	if _, leaked := revoked.Body["secret"]; leaked {
		t.Fatal("revoke response repeated the secret")
	}
	again := s.do(http.MethodPost, "/v1/admin/api-credentials/"+credentialID+"/revoke", testAdminToken, "")
	if again.Body["revokedAt"] != revoked.Body["revokedAt"] {
		t.Fatalf("second revoke changed revokedAt: %v vs %v", again.Body["revokedAt"], revoked.Body["revokedAt"])
	}

	wantError(t, s.do(http.MethodGet, "/v1/partner/me", secret, ""), http.StatusUnauthorized, "INVALID_API_SECRET")
}

func TestPartnerMeRejectsMissingOrUnknownSecrets(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	for _, secret := range []string{"", "mts_live_unknown", testAdminToken} {
		wantError(t, s.do(http.MethodGet, "/v1/partner/me", secret, ""), http.StatusUnauthorized, "INVALID_API_SECRET")
	}
}

func TestAdminRoutesRejectMissingOrWrongToken(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	for _, token := range []string{"", "wrong-token", testAdminToken + "x"} {
		wantError(t, s.do(http.MethodPost, "/v1/admin/publishers", token, `{"name":"Sneaky"}`), http.StatusUnauthorized, "INVALID_ADMIN_TOKEN")
	}
}

func TestAdminRoutesAreOffWithoutConfiguredToken(t *testing.T) {
	s := newTestServer(t, "")
	req, _ := http.NewRequest(http.MethodPost, "/v1/admin/publishers", strings.NewReader(`{"name":"Shoply"}`))
	req.Header.Set("Authorization", "Bearer ")
	rec := httptest.NewRecorder()
	s.handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("admin route answered %d with no admin token configured", rec.Code)
	}
}

func TestAdminRejectsBadInputWithContractErrors(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	publisherID := s.mustCreate("/v1/admin/publishers", `{"name":"Shoply"}`, "publisherId")
	appID := s.mustCreate("/v1/admin/publishers/"+publisherID+"/apps", `{"name":"Shoply Web","platform":"web"}`, "appId")

	cases := []struct {
		name, path, body string
		status           int
		code             string
	}{
		{"not json", "/v1/admin/publishers", `{`, http.StatusBadRequest, "INVALID_REQUEST"},
		{"unknown field", "/v1/admin/brands", `{"name":"Acme","budget":5}`, http.StatusBadRequest, "INVALID_REQUEST"},
		{"blank name", "/v1/admin/publishers", `{"name":"  "}`, http.StatusBadRequest, "INVALID_REQUEST"},
		{"bad platform", "/v1/admin/publishers/" + publisherID + "/apps", `{"name":"X","platform":"windows"}`, http.StatusBadRequest, "INVALID_REQUEST"},
		{"no gig types", "/v1/admin/apps/" + appID + "/placements", `{"name":"Earn","gigTypes":[]}`, http.StatusBadRequest, "INVALID_REQUEST"},
		{"bad environment", "/v1/admin/apps/" + appID + "/api-credentials", `{"environment":"prod"}`, http.StatusBadRequest, "INVALID_REQUEST"},
		{"unknown publisher", "/v1/admin/publishers/pub_missing/apps", `{"name":"X","platform":"ios"}`, http.StatusNotFound, "NOT_FOUND"},
		{"unknown app", "/v1/admin/apps/app_missing/api-credentials", `{"environment":"live"}`, http.StatusNotFound, "NOT_FOUND"},
		{"unknown credential", "/v1/admin/api-credentials/key_missing/revoke", ``, http.StatusNotFound, "NOT_FOUND"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := s.do(http.MethodPost, c.path, testAdminToken, c.body)
			wantError(t, res, c.status, c.code)
			if res.Body["requestId"] == "" || res.Body["requestId"] == nil {
				t.Error("error body has no requestId")
			}
		})
	}
}

func TestAdminListsTenantsWithoutSecrets(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	brandID := s.mustCreate("/v1/admin/brands", `{"name":"Listed Brand"}`, "brandId")
	publisherID := s.mustCreate("/v1/admin/publishers", `{"name":"Listed Publisher"}`, "publisherId")
	appID := s.mustCreate("/v1/admin/publishers/"+publisherID+"/apps", `{"name":"Listed App","platform":"web"}`, "appId")
	placementID := s.mustCreate("/v1/admin/apps/"+appID+"/placements", `{"name":"Earn tab","gigTypes":["video_poll"]}`, "placementId")
	credentialID := s.mustCreate("/v1/admin/apps/"+appID+"/api-credentials", `{"environment":"sandbox"}`, "credentialId")

	for path, wantID := range map[string]string{"/v1/admin/brands": brandID, "/v1/admin/publishers": publisherID} {
		if !s.listedOnSomePage(path, wantID) {
			t.Fatalf("%s never listed %s", path, wantID)
		}
	}

	apps := s.do(http.MethodGet, "/v1/admin/publishers/"+publisherID+"/apps", testAdminToken, "")
	if apps.Status != http.StatusOK || onlyItemID(apps, "appId") != appID {
		t.Fatalf("apps: %d %v", apps.Status, apps.Body)
	}
	placements := s.do(http.MethodGet, "/v1/admin/apps/"+appID+"/placements", testAdminToken, "")
	if placements.Status != http.StatusOK || onlyItemID(placements, "placementId") != placementID {
		t.Fatalf("placements: %d %v", placements.Status, placements.Body)
	}
	credentials := s.do(http.MethodGet, "/v1/admin/apps/"+appID+"/api-credentials", testAdminToken, "")
	if credentials.Status != http.StatusOK || onlyItemID(credentials, "credentialId") != credentialID {
		t.Fatalf("credentials: %d %v", credentials.Status, credentials.Body)
	}
	if _, leaked := credentials.Body["items"].([]any)[0].(map[string]any)["secret"]; leaked {
		t.Fatal("credential list returned a secret")
	}

	wantError(t, s.do(http.MethodGet, "/v1/admin/publishers/pub_missing/apps", testAdminToken, ""), http.StatusNotFound, "NOT_FOUND")
	wantError(t, s.do(http.MethodGet, "/v1/admin/apps/app_missing/placements", testAdminToken, ""), http.StatusNotFound, "NOT_FOUND")
	wantError(t, s.do(http.MethodGet, "/v1/admin/apps/app_missing/api-credentials", testAdminToken, ""), http.StatusNotFound, "NOT_FOUND")
	wantError(t, s.do(http.MethodGet, "/v1/admin/brands?limit=0", testAdminToken, ""), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.do(http.MethodGet, "/v1/admin/publishers", "", ""), http.StatusUnauthorized, "INVALID_ADMIN_TOKEN")
}

func TestAdminShowsOneTenantOfEachKind(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	brandID := s.mustCreate("/v1/admin/brands", `{"name":"Acme Foods"}`, "brandId")
	publisherID := s.mustCreate("/v1/admin/publishers", `{"name":"Shoply"}`, "publisherId")
	appID := s.mustCreate("/v1/admin/publishers/"+publisherID+"/apps", `{"name":"Shoply Web","platform":"web"}`, "appId")
	placementID := s.mustCreate("/v1/admin/apps/"+appID+"/placements", `{"name":"Earn tab","gigTypes":["video_poll"]}`, "placementId")

	cases := []struct{ path, field, want string }{
		{"/v1/admin/brands/" + brandID, "name", "Acme Foods"},
		{"/v1/admin/publishers/" + publisherID, "name", "Shoply"},
		{"/v1/admin/apps/" + appID, "publisherId", publisherID},
		{"/v1/admin/placements/" + placementID, "appId", appID},
	}
	for _, c := range cases {
		res := s.do(http.MethodGet, c.path, testAdminToken, "")
		if res.Status != http.StatusOK || res.Body[c.field] != c.want {
			t.Fatalf("GET %s: %d %v, want %s %q", c.path, res.Status, res.Body, c.field, c.want)
		}
	}
	for _, path := range []string{"/v1/admin/brands/brd_missing", "/v1/admin/publishers/pub_missing", "/v1/admin/apps/app_missing", "/v1/admin/placements/plc_missing"} {
		wantError(t, s.do(http.MethodGet, path, testAdminToken, ""), http.StatusNotFound, "NOT_FOUND")
	}
}
