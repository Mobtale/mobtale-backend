package services_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

func TestServableCampaignsForPlacementKeepsOnlyCampaignsThatCanServe(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	approve := func(id string) {
		t.Helper()
		if _, err := f.campaigns.ChangeCampaignStatus(ctx, id, models.ActionApprove); err != nil {
			t.Fatal(err)
		}
	}

	serving := f.mustCreate(t)
	f.mustFund(t, serving.ID, 5*testPricePaise, "fund-serving")
	approve(serving.ID)

	paused := f.mustCreate(t)
	f.mustFund(t, paused.ID, 5*testPricePaise, "fund-paused")
	approve(paused.ID)
	if _, err := f.campaigns.ChangeCampaignStatus(ctx, paused.ID, models.ActionPause); err != nil {
		t.Fatal(err)
	}

	f.mustCreate(t) // a draft never serves

	input := f.validInput()
	daily := int64(testPricePaise)
	input.DailyBudgetPaise = &daily
	spentForToday, err := f.campaigns.CreateCampaign(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	f.mustFund(t, spentForToday.ID, 5*testPricePaise, "fund-spent")
	approve(spentForToday.ID)
	f.spendBudget(t, spentForToday.BudgetAccountID, testPricePaise)

	got, err := f.campaigns.ServableCampaignsForPlacement(ctx, f.placementID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != serving.ID {
		t.Fatalf("got %v, want only the funded active campaign", ids(got))
	}
	if got[0].BudgetPaise != 5*testPricePaise || !got[0].ServingNow || !slices.Equal(got[0].PlacementIDs, []string{f.placementID}) {
		t.Fatalf("money or placements not filled in: %+v", got[0])
	}

	other, err := f.campaigns.ServableCampaignsForPlacement(ctx, "plc_unknown", time.Now())
	if err != nil || len(other) != 0 {
		t.Fatalf("another placement got %v, %v", ids(other), err)
	}
	later, err := f.campaigns.ServableCampaignsForPlacement(ctx, f.placementID, time.Now().Add(-2*time.Hour))
	if err != nil || len(later) != 0 {
		t.Fatalf("before the start time got %v, %v", ids(later), err)
	}
}

func ids(campaigns []models.Campaign) []string {
	out := make([]string, len(campaigns))
	for i, c := range campaigns {
		out[i] = c.ID
	}
	return out
}
