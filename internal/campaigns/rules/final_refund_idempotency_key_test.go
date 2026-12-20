package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestFinalRefundKeyDiffersFromTheRefundAtEnd(t *testing.T) {
	if got := rules.FinalRefundIdempotencyKey("cmp_1"); got != "refund:cmp_1:final" {
		t.Fatalf("key = %q", got)
	}
	if rules.FinalRefundIdempotencyKey("cmp_1") == rules.RefundIdempotencyKey("cmp_1") {
		t.Fatal("the final refund shares the key of the refund at end")
	}
	if rules.FinalRefundIdempotencyKey("cmp_1") == rules.FinalRefundIdempotencyKey("cmp_2") {
		t.Fatal("two campaigns share a final refund key")
	}
}
