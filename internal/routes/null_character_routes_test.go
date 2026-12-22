package routes_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestANullCharacterIsRefusedBeforeItReachesTheDatabase(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	wantError(t, s.do(http.MethodPost, "/v1/auth/sign-in", "", `{"email":"a\u0000@shoply.in","password":"a password"}`), http.StatusBadRequest, "INVALID_REQUEST")
	wantError(t, s.do(http.MethodPost, "/v1/admin/publishers", testAdminToken, `{"name":"Shop\u0000ly"}`), http.StatusBadRequest, "INVALID_REQUEST")

	for _, path := range []string{"/v1/admin/brands/brd%00x", "/v1/admin/campaigns?cursor=%00"} {
		rec := s.doRaw(http.MethodGet, path, "")
		var body map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if rec.Code != http.StatusBadRequest || body["code"] != "INVALID_REQUEST" {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body.String())
		}
	}
}
