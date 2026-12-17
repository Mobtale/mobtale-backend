package sdkclient

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequire(t *testing.T) {
	min, _ := ParseVersion("1.2.0")
	var seen Client
	h := Require(min)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen, _ = ClientFrom(r.Context())
	}))
	call := func(version, platform, device string) (int, string) {
		req := httptest.NewRequest(http.MethodGet, "/sdk-only", nil)
		for k, v := range map[string]string{HeaderVersion: version, HeaderPlatform: platform, HeaderDeviceID: device} {
			if v != "" {
				req.Header.Set(k, v)
			}
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var body struct{ Code string }
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		return rec.Code, body.Code
	}

	if status, _ := call("1.2.0", "android", "dev-hash"); status != http.StatusOK {
		t.Fatalf("current SDK: status %d", status)
	}
	if seen.Platform != "android" || seen.DeviceID != "dev-hash" || seen.Version.Minor != 2 {
		t.Fatalf("client in context = %+v", seen)
	}

	cases := []struct {
		name, version, platform, device string
		status                          int
		code                            string
	}{
		{"old SDK", "1.1.9", "ios", "d", http.StatusUpgradeRequired, "SDK_VERSION_UNSUPPORTED"},
		{"pre-release of min", "1.2.0-beta.1", "web", "d", http.StatusUpgradeRequired, "SDK_VERSION_UNSUPPORTED"},
		{"no version", "", "web", "d", http.StatusBadRequest, "INVALID_REQUEST"},
		{"bad version", "latest", "web", "d", http.StatusBadRequest, "INVALID_REQUEST"},
		{"no platform", "1.2.0", "", "d", http.StatusBadRequest, "INVALID_REQUEST"},
		{"unknown platform", "1.2.0", "windows", "d", http.StatusBadRequest, "INVALID_REQUEST"},
		{"no device", "1.2.0", "web", "", http.StatusBadRequest, "INVALID_REQUEST"},
		{"device too long", "1.2.0", "web", strings.Repeat("d", 129), http.StatusBadRequest, "INVALID_REQUEST"},
	}
	for _, c := range cases {
		if status, code := call(c.version, c.platform, c.device); status != c.status || code != c.code {
			t.Errorf("%s: got %d %s, want %d %s", c.name, status, code, c.status, c.code)
		}
	}
}
