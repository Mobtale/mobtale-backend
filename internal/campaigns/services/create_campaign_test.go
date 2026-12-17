package services_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

func TestCreateCampaignStartsAsUnfundedDraft(t *testing.T) {
	f := newFixture(t)
	campaign := f.mustCreate(t)

	if campaign.Status != models.StatusDraft || campaign.BudgetPaise != 0 || campaign.BudgetAccountID == 0 {
		t.Fatalf("campaign = %+v", campaign)
	}
	if !slices.Equal(campaign.PlacementIDs, []string{f.placementID}) {
		t.Fatalf("placements = %v, want the one placement once", campaign.PlacementIDs)
	}
	if len(campaign.Poll.Options) != 2 || campaign.Poll.Options[0].ID != "opt_1" || campaign.Poll.Options[1].Label != "Lime" {
		t.Fatalf("poll = %+v", campaign.Poll)
	}
	if campaign.Creative.Renditions[0].URL != "https://cdn.example.com/480.mp4" {
		t.Fatalf("creative = %+v", campaign.Creative)
	}

	again, err := f.campaigns.GetCampaign(context.Background(), campaign.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Name != campaign.Name || again.Poll.Question != campaign.Poll.Question || !again.CreatedAt.Equal(campaign.CreatedAt) {
		t.Fatalf("read back %+v, want %+v", again, campaign)
	}
}

func TestCreateCampaignRefusesUnknownBrandOrPlacement(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	input := f.validInput()
	input.BrandID = "brd_missing"
	if _, err := f.campaigns.CreateCampaign(ctx, input); !errors.Is(err, models.ErrBrandNotFound) {
		t.Fatalf("unknown brand: err = %v", err)
	}

	input = f.validInput()
	input.PlacementIDs = []string{f.placementID, "plc_missing"}
	if _, err := f.campaigns.CreateCampaign(ctx, input); !errors.Is(err, models.ErrPlacementNotFound) {
		t.Fatalf("unknown placement: err = %v", err)
	}

	var count int
	if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM campaigns WHERE brand_id = $1`, f.brandID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("a failed create left %d campaigns behind", count)
	}
}

func TestCreateCampaignRefusesARewardWorthThePrice(t *testing.T) {
	f := newFixture(t)
	input := f.validInput()
	input.RewardCredits = testPricePaise / testCreditValuePaise
	if _, err := f.campaigns.CreateCampaign(context.Background(), input); !errors.Is(err, models.ErrInvalidPricing) {
		t.Fatalf("err = %v, want ErrInvalidPricing", err)
	}
}

func TestUnknownCampaignIsNotFound(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if _, err := f.campaigns.GetCampaign(ctx, "cmp_missing"); !errors.Is(err, models.ErrCampaignNotFound) {
		t.Errorf("get: %v", err)
	}
	if _, err := f.campaigns.FundCampaign(ctx, "cmp_missing", 100, "k"); !errors.Is(err, models.ErrCampaignNotFound) {
		t.Errorf("fund: %v", err)
	}
	if _, err := f.campaigns.ChangeCampaignStatus(ctx, "cmp_missing", models.ActionApprove); !errors.Is(err, models.ErrCampaignNotFound) {
		t.Errorf("approve: %v", err)
	}
}
