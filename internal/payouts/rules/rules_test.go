package rules_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/payouts/models"
	"github.com/Mobtale/mobtale-backend/internal/payouts/rules"
)

func TestValidatePayout(t *testing.T) {
	if err := rules.ValidatePayout("UTR-1", 100); err != nil {
		t.Fatalf("valid payout: %v", err)
	}
	cases := []struct {
		ref    string
		amount int64
		want   error
	}{
		{"UTR-1", 0, models.ErrInvalidAmount},
		{"UTR-1", -5, models.ErrInvalidAmount},
		{"", 100, models.ErrInvalidPayoutRef},
		{strings.Repeat("r", models.MaxPayoutRefLength+1), 100, models.ErrInvalidPayoutRef},
	}
	for _, c := range cases {
		if err := rules.ValidatePayout(c.ref, c.amount); !errors.Is(err, c.want) {
			t.Errorf("ValidatePayout(%d chars, %d) = %v, want %v", len(c.ref), c.amount, err, c.want)
		}
	}
}

func TestPayoutKeyIsPerPublisherAndRef(t *testing.T) {
	if got := rules.PayoutKey("pub_1", "UTR-1"); got != "payout:pub_1:UTR-1" {
		t.Fatalf("PayoutKey = %q", got)
	}
}

func TestNewPayoutIDIsPrefixedAndUnique(t *testing.T) {
	a, b := rules.NewPayoutID(), rules.NewPayoutID()
	if !strings.HasPrefix(a, models.IDPrefixPayout) || a == b {
		t.Fatalf("ids %q %q", a, b)
	}
}

func TestSplitPayoutTakesRedeemedCreditsFirst(t *testing.T) {
	cases := []struct{ amount, redeemed, wantRedeemed, wantPayable int64 }{
		{300, 500, 300, 0},
		{800, 500, 500, 300},
		{800, 0, 0, 800},
	}
	for _, c := range cases {
		r, p := rules.SplitPayout(c.amount, c.redeemed)
		if r != c.wantRedeemed || p != c.wantPayable {
			t.Errorf("SplitPayout(%d, %d) = %d, %d; want %d, %d", c.amount, c.redeemed, r, p, c.wantRedeemed, c.wantPayable)
		}
	}
}
