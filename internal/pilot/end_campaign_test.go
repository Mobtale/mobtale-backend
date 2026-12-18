package pilot

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestEndCampaignWaitsForTheStopWebhook(t *testing.T) {
	run, _ := afterGig(t)
	if err := run.EndCampaign(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestEndCampaignFailsWithoutTheStopWebhook(t *testing.T) {
	run, api := afterGig(t)
	run.settings.WaitTimeout = 20 * time.Millisecond
	api.override("POST /v1/admin/campaigns/cmp_1/end", statusAnswer(http.StatusOK, `{"status":"ended"}`))
	if err := run.EndCampaign(context.Background()); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want a timeout waiting for campaign.paused", err)
	}
}
