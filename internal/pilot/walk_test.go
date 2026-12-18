package pilot

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestWalkPlaysTheWholeGig(t *testing.T) {
	run, api := newTestRun(t)
	if err := run.Walk(context.Background(), discardLog()); err != nil {
		t.Fatal(err)
	}
	if api.paidOut != 550 {
		t.Fatalf("paid out %d, want the 300 redeemed plus the 250 share", api.paidOut)
	}
}

func TestWalkNamesTheStepThatFailed(t *testing.T) {
	run, api := newTestRun(t)
	api.override("POST /v1/redemptions", statusAnswer(http.StatusConflict, `{"code":"INSUFFICIENT_CREDITS"}`))
	err := run.Walk(context.Background(), discardLog())
	if err == nil || !strings.Contains(err.Error(), "step 6, redeem part of the reward") || !strings.Contains(err.Error(), "INSUFFICIENT_CREDITS") {
		t.Fatalf("err = %v, want step 6 named with the API's answer", err)
	}
}

func TestWalkFailsWhenAWebhookFailedItsSignature(t *testing.T) {
	run, api := newTestRun(t)
	api.override("POST /v1/admin/campaigns/cmp_1/end", func(w http.ResponseWriter, r *http.Request) {
		api.receiver.ServeHTTP(nopRecorder(), signedWebhook(t, "whsec_wrong", "evt_9", "campaign.paused", nil))
		api.sendWebhook("evt_4", "campaign.paused", map[string]any{"campaignId": "cmp_1", "status": "ended"})
		statusAnswer(http.StatusOK, `{"status":"ended"}`)(w, r)
	})
	if err := run.Walk(context.Background(), discardLog()); err == nil || !strings.Contains(err.Error(), "1 webhooks failed the signature check") {
		t.Fatalf("err = %v, want the bad signature reported", err)
	}
}
