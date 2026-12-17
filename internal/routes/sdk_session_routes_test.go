package routes_test

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestPartnerCreatesSdkSession(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	secret, _ := s.mustSecret("live")

	before := time.Now()
	res := s.do(http.MethodPost, "/v1/sdk/sessions", secret, `{"partnerUserRef":"user-42"}`)
	if res.Status != http.StatusCreated || res.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("create: %d %v %v", res.Status, res.Header, res.Body)
	}
	if res.Body["environment"] != "live" || !strings.HasPrefix(res.Body["sessionId"].(string), "ses_") {
		t.Fatalf("body = %v", res.Body)
	}
	token := res.Body["sessionToken"].(string)
	if token == "" || strings.Contains(token, secret) {
		t.Fatalf("sessionToken %q must be new and must not contain the API secret", token)
	}
	expiresAt, err := time.Parse(time.RFC3339, res.Body["expiresAt"].(string))
	if err != nil {
		t.Fatal(err)
	}
	if ttl := expiresAt.Sub(before); ttl < testSessionTTL-time.Minute || ttl > testSessionTTL+time.Minute {
		t.Fatalf("session lasts %v, want about %v", ttl, testSessionTTL)
	}

	second := s.do(http.MethodPost, "/v1/sdk/sessions", secret, `{"partnerUserRef":"user-42"}`)
	if second.Status != http.StatusCreated || second.Body["sessionToken"] == token {
		t.Fatalf("a second session must get its own token: %d %v", second.Status, second.Body)
	}
}

func TestSdkSessionNeedsLiveSecret(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	secret, credentialID := s.mustSecret("sandbox")
	revoked := s.do(http.MethodPost, "/v1/admin/api-credentials/"+credentialID+"/revoke", testAdminToken, "")
	if revoked.Status != http.StatusOK {
		t.Fatalf("revoke: %d %v", revoked.Status, revoked.Body)
	}

	for name, bearer := range map[string]string{
		"no secret":      "",
		"unknown secret": "mts_sandbox_unknown",
		"revoked secret": secret,
		"admin token":    testAdminToken,
	} {
		t.Run(name, func(t *testing.T) {
			wantError(t, s.do(http.MethodPost, "/v1/sdk/sessions", bearer, `{"partnerUserRef":"user-42"}`), http.StatusUnauthorized, "INVALID_API_SECRET")
		})
	}
}

func TestSdkSessionRejectsBadRequests(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	secret, _ := s.mustSecret("sandbox")

	for name, body := range map[string]string{
		"empty body":        "",
		"missing ref":       `{}`,
		"empty ref":         `{"partnerUserRef":""}`,
		"email as ref":      `{"partnerUserRef":"someone@example.com"}`,
		"too long":          `{"partnerUserRef":"` + strings.Repeat("x", 129) + `"}`,
		"padded ref":        `{"partnerUserRef":" user-42"}`,
		"unknown field":     `{"partnerUserRef":"user-42","phone":"9999999999"}`,
		"not json":          `partnerUserRef=user-42`,
		"ref is not string": `{"partnerUserRef":42}`,
	} {
		t.Run(name, func(t *testing.T) {
			wantError(t, s.do(http.MethodPost, "/v1/sdk/sessions", secret, body), http.StatusBadRequest, "INVALID_REQUEST")
		})
	}
}
