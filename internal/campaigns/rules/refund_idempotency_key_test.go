package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestRefundIdempotencyKeyIsOnePerCampaign(t *testing.T) {
	if got := rules.RefundIdempotencyKey("cmp_1"); got != "refund:cmp_1" {
		t.Fatalf("key = %q", got)
	}
	if rules.RefundIdempotencyKey("cmp_1") == rules.RefundIdempotencyKey("cmp_2") {
		t.Fatal("two campaigns share a refund key")
	}
}
