package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestFundIdempotencyKeyIsScopedToTheCampaign(t *testing.T) {
	if a, b := rules.FundIdempotencyKey("cmp_a", "k1"), rules.FundIdempotencyKey("cmp_b", "k1"); a == b || a != "fund:cmp_a:k1" {
		t.Fatalf("keys %q, %q", a, b)
	}
}
