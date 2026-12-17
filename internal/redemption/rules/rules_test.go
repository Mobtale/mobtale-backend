package rules_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/redemption/models"
	"github.com/Mobtale/mobtale-backend/internal/redemption/rules"
)

func TestNewRedemptionIDIsPrefixedAndUnique(t *testing.T) {
	a, b := rules.NewRedemptionID(), rules.NewRedemptionID()
	if !strings.HasPrefix(a, models.IDPrefixRedemption) || a == b {
		t.Fatalf("ids %q %q", a, b)
	}
}

func TestValidateReserveRequest(t *testing.T) {
	ok := models.ReserveRequest{PartnerUserRef: "u", OrderRef: "order-1", AmountCredits: 1}
	if err := rules.ValidateReserveRequest(ok); err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		req  models.ReserveRequest
		want error
	}{
		"no order":    {models.ReserveRequest{AmountCredits: 1}, models.ErrInvalidOrderRef},
		"long order":  {models.ReserveRequest{OrderRef: strings.Repeat("x", 129), AmountCredits: 1}, models.ErrInvalidOrderRef},
		"zero amount": {models.ReserveRequest{OrderRef: "o", AmountCredits: 0}, models.ErrInvalidAmount},
		"negative":    {models.ReserveRequest{OrderRef: "o", AmountCredits: -5}, models.ErrInvalidAmount},
	}
	for name, c := range cases {
		if err := rules.ValidateReserveRequest(c.req); err != c.want {
			t.Errorf("%s: got %v, want %v", name, err, c.want)
		}
	}
	if err := rules.ValidateReserveRequest(models.ReserveRequest{OrderRef: strings.Repeat("é", 128), AmountCredits: 1}); err != nil {
		t.Errorf("128 characters counted as bytes: %v", err)
	}
}

func TestAmountPaise(t *testing.T) {
	if p, err := rules.AmountPaise(40, 100); err != nil || p != 4000 {
		t.Fatalf("40 credits at Rs 1: %d, %v", p, err)
	}
	if _, err := rules.AmountPaise(math.MaxInt64/2, 100); err != models.ErrInvalidAmount {
		t.Fatalf("overflow: %v", err)
	}
	if _, err := rules.AmountPaise(0, 100); err != models.ErrInvalidAmount {
		t.Fatalf("zero: %v", err)
	}
}

func TestStatusAtExpiresOpenReservations(t *testing.T) {
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	r := models.Redemption{Status: models.StatusReserved, ExpiresAt: now}
	if got := rules.StatusAt(r, now.Add(-time.Second)); got != models.StatusReserved {
		t.Errorf("before expiry: %s", got)
	}
	if got := rules.StatusAt(r, now); got != models.StatusExpired {
		t.Errorf("at expiry: %s", got)
	}
	r.Status = models.StatusConfirmed
	if got := rules.StatusAt(r, now.Add(time.Hour)); got != models.StatusConfirmed {
		t.Errorf("confirmed stays confirmed: %s", got)
	}
}

func TestIsSameOrder(t *testing.T) {
	r := models.Redemption{PartnerUserID: "pu_1", AmountCredits: 40}
	if !rules.IsSameOrder(r, "pu_1", 40) || rules.IsSameOrder(r, "pu_1", 41) || rules.IsSameOrder(r, "pu_2", 40) {
		t.Fatal("same order must match user and amount")
	}
}

func TestIsOwnedBy(t *testing.T) {
	r := models.Redemption{PublisherID: "pub_1", Environment: "live"}
	if !rules.IsOwnedBy(r, models.Caller{PublisherID: "pub_1", Environment: "live"}) {
		t.Fatal("owner refused")
	}
	if rules.IsOwnedBy(r, models.Caller{PublisherID: "pub_1", Environment: "sandbox"}) || rules.IsOwnedBy(r, models.Caller{PublisherID: "pub_2", Environment: "live"}) {
		t.Fatal("another publisher or environment allowed")
	}
}
