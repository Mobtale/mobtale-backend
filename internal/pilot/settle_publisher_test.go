package pilot

import (
	"context"
	"net/http"
	"testing"
)

func TestSettlePublisherPaysOutAllThatIsOwed(t *testing.T) {
	run, api := afterGig(t)
	if err := run.Redeem(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := run.SettlePublisher(context.Background()); err != nil {
		t.Fatal(err)
	}
	if body := api.body("POST /v1/admin/publishers/pub_1/payouts"); body["amountPaise"] != 550.0 || body["payoutRef"] != "pilot-payout-"+testRunID {
		t.Fatalf("payout body %v", body)
	}
}

func TestSettlePublisherFailsWhenRedeemedPaiseIsMissing(t *testing.T) {
	run, api := afterGig(t)
	if err := run.Redeem(context.Background()); err != nil {
		t.Fatal(err)
	}
	api.override("GET /v1/admin/publishers/pub_1/payable", statusAnswer(http.StatusOK, `{"owedPaise":250,"redeemedPaise":0,"revenueSharePaise":250,"paidOutPaise":0}`))
	if err := run.SettlePublisher(context.Background()); err == nil {
		t.Fatal("payable without the redemption passed")
	}
}
