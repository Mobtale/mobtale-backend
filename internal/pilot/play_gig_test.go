package pilot

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestPlayGigCompletesTheGigWithTheFirstOption(t *testing.T) {
	run, api := newTestRun(t)
	run.secret, run.placementID = testPartnerSecret, "plc_1"
	if err := run.PlayGig(context.Background()); err != nil {
		t.Fatal(err)
	}
	if run.sessionToken != testSessionToken || run.deliveryID != "dlv_1" || run.engagementID != "eng_1" {
		t.Fatalf("run %+v", run)
	}
	done := api.body("POST /v1/engagements/eng_1/complete")
	if done["startToken"] != "st_1" || done["answerOptionId"] != "opt_1" || done["idempotencyKey"] != "pilot-complete-"+testRunID {
		t.Fatalf("complete body %v", done)
	}
	if api.body("POST /v1/sdk/sessions")["partnerUserRef"] != "pilot-user-"+testRunID {
		t.Fatalf("session body %v", api.body("POST /v1/sdk/sessions"))
	}
}

func TestPlayGigFailsOnAnotherReward(t *testing.T) {
	run, api := newTestRun(t)
	run.secret, run.placementID = testPartnerSecret, "plc_1"
	api.override("POST /v1/engagements/eng_1/complete", statusAnswer(http.StatusOK, `{"status":"verified","creditsEarned":4}`))
	if err := run.PlayGig(context.Background()); err == nil || !strings.Contains(err.Error(), "want verified with 5") {
		t.Fatalf("err = %v, want the reward mismatch", err)
	}
}

func TestPlayGigSaysWhyNoGigCame(t *testing.T) {
	run, api := newTestRun(t)
	run.secret, run.placementID = testPartnerSecret, "plc_1"
	api.override("POST /v1/ad-requests", statusAnswer(http.StatusOK, `{"gigs":[],"emptyReason":"NO_GIGS"}`))
	if err := run.PlayGig(context.Background()); err == nil || !strings.Contains(err.Error(), "NO_GIGS") {
		t.Fatalf("err = %v, want the empty reason", err)
	}
	api.override("POST /v1/ad-requests", statusAnswer(http.StatusNotFound, `{}`))
	if err := run.PlayGig(context.Background()); err == nil || !strings.Contains(err.Error(), "MOBTALE_DELIVERY_SIGNING_KEY") {
		t.Fatalf("err = %v, want a hint to set the delivery key", err)
	}
}
