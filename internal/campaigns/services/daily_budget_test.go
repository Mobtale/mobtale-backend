package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

func TestDailyBudgetStopsServingOnceTodaysSpendReachesIt(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	input := f.validInput()
	daily := int64(2 * testPricePaise)
	input.DailyBudgetPaise = &daily
	campaign, err := f.campaigns.CreateCampaign(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	if campaign.DailyBudgetPaise == nil || *campaign.DailyBudgetPaise != daily || campaign.ServingNow {
		t.Fatalf("new draft = daily %v, serving %v; want the cap stored and not serving", campaign.DailyBudgetPaise, campaign.ServingNow)
	}
	f.mustFund(t, campaign.ID, 10*testPricePaise, "k")
	active, err := f.campaigns.ChangeCampaignStatus(ctx, campaign.ID, models.ActionApprove)
	if err != nil || !active.ServingNow {
		t.Fatalf("approved = serving %v, err %v; want serving", active.ServingNow, err)
	}

	f.spendBudget(t, campaign.BudgetAccountID, testPricePaise)
	got, _ := f.campaigns.GetCampaign(ctx, campaign.ID)
	if got.SpentTodayPaise != testPricePaise || !got.ServingNow {
		t.Fatalf("after one engagement: spent %d, serving %v; want %d and serving", got.SpentTodayPaise, got.ServingNow, testPricePaise)
	}
	f.spendBudget(t, campaign.BudgetAccountID, testPricePaise)
	got, _ = f.campaigns.GetCampaign(ctx, campaign.ID)
	if got.SpentTodayPaise != daily || got.ServingNow || got.BudgetPaise != 8*testPricePaise {
		t.Fatalf("after two: spent %d, serving %v, budget %d; want %d, not serving, %d left", got.SpentTodayPaise, got.ServingNow, got.BudgetPaise, daily, 8*testPricePaise)
	}
}

func TestDailyBudgetBelowThePriceIsRefused(t *testing.T) {
	f := newFixture(t)
	input := f.validInput()
	short := int64(testPricePaise - 1)
	input.DailyBudgetPaise = &short
	if _, err := f.campaigns.CreateCampaign(context.Background(), input); !errors.Is(err, models.ErrInvalidDailyBudget) {
		t.Fatalf("err = %v, want ErrInvalidDailyBudget", err)
	}
}
