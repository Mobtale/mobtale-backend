package pilot

import (
	"context"
	"net/http"
	"testing"
)

func TestRedeemReservesConfirmsAndChecksWhatIsLeft(t *testing.T) {
	run, api := afterGig(t)
	if err := run.Redeem(context.Background()); err != nil {
		t.Fatal(err)
	}
	if run.redemptionID != "rdm_1" || run.redeemedPaise != 300 {
		t.Fatalf("redemption %q for %d paise", run.redemptionID, run.redeemedPaise)
	}
	if body := api.body("POST /v1/redemptions"); body["orderRef"] != "pilot-order-"+testRunID || body["amountCredits"] != 3.0 {
		t.Fatalf("reserve body %v", body)
	}
}

func TestRedeemFailsWhenConfirmLeavesCreditsHeld(t *testing.T) {
	run, api := afterGig(t)
	api.override("POST /v1/redemptions/rdm_1/confirm", statusAnswer(http.StatusOK, `{"status":"confirmed"}`))
	if err := run.Redeem(context.Background()); err == nil {
		t.Fatal("credits still held after confirm passed")
	}
}
