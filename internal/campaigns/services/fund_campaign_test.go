package services_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

func TestFundCampaignMovesBrandCashIntoTheBudget(t *testing.T) {
	f := newFixture(t)
	campaign := f.mustCreate(t)

	funded := f.mustFund(t, campaign.ID, 50000, "invoice-1")
	if funded.BudgetPaise != 50000 {
		t.Fatalf("budget = %d, want 50000", funded.BudgetPaise)
	}
	funded = f.mustFund(t, campaign.ID, 2500, "invoice-2")
	if funded.BudgetPaise != 52500 || f.brandCashBalance(t) != -52500 {
		t.Fatalf("budget = %d, brand cash = %d, want 52500 and -52500", funded.BudgetPaise, f.brandCashBalance(t))
	}
}

func TestFundCampaignRetryMovesMoneyOnce(t *testing.T) {
	f := newFixture(t)
	campaign := f.mustCreate(t)

	var wg sync.WaitGroup
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := f.campaigns.FundCampaign(context.Background(), campaign.ID, 50000, "invoice-1"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if again := f.mustFund(t, campaign.ID, 50000, "invoice-1"); again.BudgetPaise != 50000 {
		t.Fatalf("budget = %d after retries, want 50000", again.BudgetPaise)
	}

	_, err := f.campaigns.FundCampaign(context.Background(), campaign.ID, 70000, "invoice-1")
	if !errors.Is(err, models.ErrFundingKeyReused) {
		t.Fatalf("same key, other amount: err = %v, want ErrFundingKeyReused", err)
	}
	if got, _ := f.campaigns.GetCampaign(context.Background(), campaign.ID); got.BudgetPaise != 50000 {
		t.Fatalf("budget = %d, want 50000 after the refused retry", got.BudgetPaise)
	}
}

func TestFundCampaignKeysAreScopedPerCampaign(t *testing.T) {
	f := newFixture(t)
	first, second := f.mustCreate(t), f.mustCreate(t)
	f.mustFund(t, first.ID, 1000, "invoice-1")
	if funded := f.mustFund(t, second.ID, 3000, "invoice-1"); funded.BudgetPaise != 3000 {
		t.Fatalf("second campaign budget = %d, want 3000", funded.BudgetPaise)
	}
}

func TestFundCampaignRefusesBadAmountsAndEndedCampaigns(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	campaign := f.mustCreate(t)

	if _, err := f.campaigns.FundCampaign(ctx, campaign.ID, 0, "k"); !errors.Is(err, models.ErrInvalidFunding) {
		t.Fatalf("zero amount: %v", err)
	}
	if _, err := f.campaigns.ChangeCampaignStatus(ctx, campaign.ID, models.ActionEnd); err != nil {
		t.Fatal(err)
	}
	if _, err := f.campaigns.FundCampaign(ctx, campaign.ID, 1000, "late"); !errors.Is(err, models.ErrStatusConflict) {
		t.Fatalf("ended campaign: err = %v, want ErrStatusConflict", err)
	}
	if got, _ := f.campaigns.GetCampaign(ctx, campaign.ID); got.BudgetPaise != 0 {
		t.Fatalf("budget = %d, want 0", got.BudgetPaise)
	}
}
