package rules_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/verification/models"
	"github.com/Mobtale/mobtale-backend/internal/verification/rules"
)

var key = []byte("test-signing-key-0123456789abcdef")

func engagement(now time.Time) models.Engagement {
	return models.Engagement{
		ID: "eng_1", DeliveryID: "dlv_1", PartnerUserID: "pu_1", AppID: "app_1", Environment: "live",
		DeviceIDHash: rules.HashDeviceID("device-1"), StartedAt: now, StartTokenExpiresAt: now.Add(24 * time.Hour),
	}
}

func TestNewEngagementID(t *testing.T) {
	a, b := rules.NewEngagementID(), rules.NewEngagementID()
	if !strings.HasPrefix(a, "eng_") || len(a) != 4+24 || a == b {
		t.Fatalf("got %q and %q", a, b)
	}
}

func TestStartTokenBindsTheEngagementUntilItExpires(t *testing.T) {
	now := time.Now()
	e := engagement(now)
	token := rules.StartToken(key, e)
	if token != rules.StartToken(key, e) {
		t.Fatal("a start token should be the same every time")
	}
	if !rules.IsStartTokenFor(key, token, e, now.Add(time.Hour)) {
		t.Fatal("own token rejected")
	}
	other := e
	other.PartnerUserID = "pu_2"
	cases := map[string]bool{
		"expired":      rules.IsStartTokenFor(key, token, e, e.StartTokenExpiresAt),
		"another user": rules.IsStartTokenFor(key, token, other, now),
		"another key":  rules.IsStartTokenFor([]byte("another-key-0123456789abcdefghij"), token, e, now),
		"garbage":      rules.IsStartTokenFor(key, "!!", e, now),
		"empty":        rules.IsStartTokenFor(key, "", e, now),
	}
	for name, ok := range cases {
		if ok {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestHashDeviceIDHidesTheID(t *testing.T) {
	h := rules.HashDeviceID("device-1")
	if len(h) != 64 || strings.Contains(h, "device") || h == rules.HashDeviceID("device-2") {
		t.Fatalf("got %q", h)
	}
}

func TestMinWatch(t *testing.T) {
	if got := rules.MinWatch(30_000, 9500); got != 28500*time.Millisecond {
		t.Fatalf("got %v", got)
	}
}

func TestRejectionReason(t *testing.T) {
	now := time.Now()
	e := engagement(now)
	terms := models.CampaignTerms{VideoDurationMs: 10_000}
	s := models.Settings{MinWatchBasisPoints: 9500}
	cases := []struct {
		name   string
		device string
		at     time.Time
		want   string
	}{
		{"watched long enough", "device-1", now.Add(9500 * time.Millisecond), ""},
		{"too fast", "device-1", now.Add(9 * time.Second), models.RejectionTooFast},
		{"another device", "device-2", now.Add(time.Minute), models.RejectionDeviceMismatch},
	}
	for _, tc := range cases {
		if got := rules.RejectionReason(e, rules.HashDeviceID(tc.device), terms, s, tc.at); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestIsPollOption(t *testing.T) {
	options := []string{"a", "b"}
	if !rules.IsPollOption("b", options) || rules.IsPollOption("c", options) || rules.IsPollOption("", []string{""}) {
		t.Fatal("wrong answer check")
	}
}

func TestValidateCompleteRequest(t *testing.T) {
	ok := models.CompleteRequest{StartToken: "t", IdempotencyKey: "k"}
	if err := rules.ValidateCompleteRequest(ok); err != nil {
		t.Fatal(err)
	}
	noToken := ok
	noToken.StartToken = ""
	if err := rules.ValidateCompleteRequest(noToken); !errors.Is(err, models.ErrMissingStartToken) {
		t.Errorf("no token: %v", err)
	}
	for _, k := range []string{"", strings.Repeat("k", 129)} {
		bad := ok
		bad.IdempotencyKey = k
		if err := rules.ValidateCompleteRequest(bad); !errors.Is(err, models.ErrInvalidIdempotencyKey) {
			t.Errorf("key of %d: %v", len(k), err)
		}
	}
}

func TestIsEngagementOf(t *testing.T) {
	e := engagement(time.Now())
	r := models.Requester{PartnerUserID: "pu_1", AppID: "app_1", Environment: "live"}
	if !rules.IsEngagementOf(e, r) {
		t.Fatal("own engagement refused")
	}
	r.AppID = "app_2"
	if rules.IsEngagementOf(e, r) {
		t.Fatal("another app's engagement accepted")
	}
}

func TestIsSignedStartTokenIgnoresExpiry(t *testing.T) {
	e := engagement(time.Now())
	token := rules.StartToken(key, e)
	if !rules.IsSignedStartToken(key, token, e) || rules.IsSignedStartToken(key, token+"x", e) {
		t.Fatal("wrong signature check")
	}
}

func TestRejectedErrorIsFraudDetected(t *testing.T) {
	var err error = models.RejectedError{EngagementID: "eng_1", Reason: models.RejectionTooFast}
	if !errors.Is(err, models.ErrFraudDetected) || strings.Contains(err.Error(), "too_fast") {
		t.Fatalf("got %v", err)
	}
}

func TestIsReversalReason(t *testing.T) {
	for _, ok := range []string{models.ReversalFraud, models.ReversalBrandRefund, models.ReversalMistake} {
		if !rules.IsReversalReason(ok) {
			t.Errorf("%q should be a reversal reason", ok)
		}
	}
	for _, bad := range []string{"", "Fraud", "chargeback"} {
		if rules.IsReversalReason(bad) {
			t.Errorf("%q should not be a reversal reason", bad)
		}
	}
}
