package rules_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
	"github.com/Mobtale/mobtale-backend/internal/webhooks/rules"
)

const testKey = "webhooks-rules-test-signing-key-0123456789"

func TestNewIDsHaveTheirPrefixesAndDiffer(t *testing.T) {
	a, b := rules.NewEventID(), rules.NewEventID()
	if !strings.HasPrefix(a, models.IDPrefixEvent) || a == b || !strings.HasPrefix(rules.NewEndpointID(), models.IDPrefixEndpoint) {
		t.Fatalf("got %q %q", a, b)
	}
}

func TestEndpointSecretIsStablePerEndpoint(t *testing.T) {
	first := rules.EndpointSecret(testKey, "whe_1")
	if first != rules.EndpointSecret(testKey, "whe_1") || !strings.HasPrefix(first, models.SecretPrefix) {
		t.Fatalf("secret %q should be stable and prefixed", first)
	}
	if first == rules.EndpointSecret(testKey, "whe_2") || first == rules.EndpointSecret(testKey+"x", "whe_1") {
		t.Fatal("another endpoint or key must give another secret")
	}
}

func TestSignatureIsHMACOfTimestampDotBody(t *testing.T) {
	body := []byte(`{"eventId":"evt_1"}`)
	mac := hmac.New(sha256.New, []byte("whsec_abc"))
	mac.Write([]byte("1700000000." + string(body)))
	if got := rules.Signature("whsec_abc", 1700000000, body); got != hex.EncodeToString(mac.Sum(nil)) {
		t.Fatalf("got %s", got)
	}
}

func TestSignedHeaders(t *testing.T) {
	now := time.Unix(1700000000, 0)
	body := []byte(`{}`)
	h := rules.SignedHeaders("whsec_abc", "evt_1", body, now)
	if h[models.HeaderEventID] != "evt_1" || h[models.HeaderTimestamp] != "1700000000" || h[models.HeaderSignature] != rules.Signature("whsec_abc", 1700000000, body) || h["Content-Type"] != "application/json" {
		t.Fatalf("got %v", h)
	}
}

func TestEventBody(t *testing.T) {
	at := time.Date(2026, 12, 17, 10, 0, 0, 0, time.FixedZone("IST", 19800))
	raw, err := rules.EventBody("evt_1", models.EventCreditsIssued, at, map[string]any{"credits": 9})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got["eventId"] != "evt_1" || got["type"] != "credits.issued" || got["createdAt"] != "2026-12-17T04:30:00Z" || got["data"].(map[string]any)["credits"] != float64(9) {
		t.Fatalf("got %v", got)
	}
	empty, _ := rules.EventBody("evt_2", models.EventSDKDeprecated, at, nil)
	if !strings.Contains(string(empty), `"data":{}`) {
		t.Fatalf("nil data should be an empty object: %s", empty)
	}
}

func TestRetryAtDoublesUpToTheMax(t *testing.T) {
	now := time.Unix(0, 0)
	for attempts, want := range map[int]time.Duration{1: 30 * time.Second, 2: time.Minute, 3: 2 * time.Minute, 20: time.Hour} {
		if got := rules.RetryAt(attempts, 30*time.Second, time.Hour, now).Sub(now); got != want {
			t.Fatalf("after %d attempts waited %v, want %v", attempts, got, want)
		}
	}
}

func TestValidateEndpointURL(t *testing.T) {
	for _, ok := range []string{"https://partner.example.com/hooks/mobtale", "https://93.184.216.34:8443/x?y=1", "https://[2606:4700::1111]/x"} {
		if err := rules.ValidateEndpointURL(ok, false, false); err != nil {
			t.Fatalf("%s: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "http://partner.example.com", "ftp://x", "https://", "https://user:pw@partner.example.com", "https://x#frag", "/relative", "https://" + strings.Repeat("a", 2048)} {
		if err := rules.ValidateEndpointURL(bad, false, false); !errors.Is(err, models.ErrInvalidURL) {
			t.Fatalf("%q: %v, want ErrInvalidURL", bad, err)
		}
	}
	for _, private := range []string{
		"https://localhost/hook", "https://api.localhost/hook", "https://127.0.0.1/hook", "https://10.0.0.1:8443/x",
		"https://172.16.0.1/x", "https://192.168.1.1/x", "https://169.254.169.254/latest", "https://100.64.0.1/x",
		"https://[::1]/x", "https://[fd00::1]/x", "https://[::ffff:10.0.0.1]/x", "https://0.0.0.0/x",
		"https://metadata.google.internal/x", "https://printer.local/x", "https://intranet/x",
	} {
		if err := rules.ValidateEndpointURL(private, false, false); !errors.Is(err, models.ErrPrivateURL) {
			t.Fatalf("%q: %v, want ErrPrivateURL", private, err)
		}
	}
	if err := rules.ValidateEndpointURL("http://localhost:9000/hook", true, true); err != nil {
		t.Fatalf("http to localhost with both allowed: %v", err)
	}
	if err := rules.ValidateEndpointURL("http://localhost:9000/hook", true, false); !errors.Is(err, models.ErrPrivateURL) {
		t.Fatalf("http to localhost with only http allowed: %v", err)
	}
}

func TestIsPublicAddress(t *testing.T) {
	for _, raw := range []string{"93.184.216.34", "8.8.8.8", "2606:4700::1111"} {
		if !rules.IsPublicAddress(netip.MustParseAddr(raw)) {
			t.Errorf("%s: want public", raw)
		}
	}
	for _, raw := range []string{
		"127.0.0.1", "10.1.1.1", "172.31.255.255", "192.168.0.1", "169.254.169.254", "100.100.100.200", "0.0.0.0",
		"224.0.0.1", "255.255.255.255", "198.18.0.1", "192.0.2.1", "::1", "::", "fe80::1", "fd12::1", "ff02::1",
		"::ffff:127.0.0.1", "64:ff9b::a00:1", "2001:db8::1",
	} {
		if rules.IsPublicAddress(netip.MustParseAddr(raw)) {
			t.Errorf("%s: want not public", raw)
		}
	}
}

func TestIsLocalHostName(t *testing.T) {
	for _, host := range []string{"localhost", "LOCALHOST.", "a.localhost", "metadata.google.internal", "nas.local", "router.lan", "box.home.arpa"} {
		if !rules.IsLocalHostName(host) {
			t.Errorf("%s: want local", host)
		}
	}
	for _, host := range []string{"partner.example.com", "localhost.example.com", "internal.example.com"} {
		if rules.IsLocalHostName(host) {
			t.Errorf("%s: want not local", host)
		}
	}
}

func TestSmallRules(t *testing.T) {
	if !rules.IsEnvironment("live") || !rules.IsEnvironment("sandbox") || rules.IsEnvironment("prod") {
		t.Fatal("IsEnvironment")
	}
	if !rules.IsDelivered(200) || !rules.IsDelivered(204) || rules.IsDelivered(301) || rules.IsDelivered(500) || rules.IsDelivered(0) {
		t.Fatal("IsDelivered")
	}
	long := strings.Repeat("é", models.MaxErrorLength+10)
	if got := rules.TruncateError(long); len([]rune(got)) != models.MaxErrorLength || rules.TruncateError("short") != "short" {
		t.Fatal("TruncateError")
	}
}
