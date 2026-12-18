package pilot

import (
	"context"
	"net/http"
	"testing"
)

func TestSeedCreatesAFundedCampaignFromSettings(t *testing.T) {
	run, api := newTestRun(t)
	if err := run.Seed(context.Background()); err != nil {
		t.Fatal(err)
	}
	if run.brandID != "brd_1" || run.publisherID != "pub_1" || run.appID != "app_1" || run.placementID != "plc_1" || run.secret != testPartnerSecret || run.campaignID != "cmp_1" {
		t.Fatalf("seeded ids %+v", run)
	}
	campaign := api.body("POST /v1/admin/campaigns")
	creative := campaign["creative"].(map[string]any)
	if campaign["pricePaise"] != 1000.0 || campaign["rewardCredits"] != 5.0 || creative["durationMs"] != 1.0 || campaign["placementIds"].([]any)[0] != "plc_1" {
		t.Fatalf("campaign body %v", campaign)
	}
	if creative["thumbnailUrl"] != "https://cdn.example.com/pilot/thumb.jpg" || campaign["name"] != "Pilot campaign "+testRunID {
		t.Fatalf("campaign body %v", campaign)
	}
	fund := api.body("POST /v1/admin/campaigns/cmp_1/fund")
	if fund["amountPaise"] != 50000.0 || fund["idempotencyKey"] != "pilot-fund-"+testRunID {
		t.Fatalf("fund body %v", fund)
	}
}

func TestSeedStopsAtTheFirstRefusal(t *testing.T) {
	run, api := newTestRun(t)
	api.override("POST /v1/admin/publishers", statusAnswer(http.StatusUnauthorized, `{}`))
	if err := run.Seed(context.Background()); err == nil || run.publisherID != "" || run.campaignID != "" {
		t.Fatalf("err = %v, ids %+v; want a stop with no campaign", err, run)
	}
}
