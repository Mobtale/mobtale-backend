package services_test

import (
	"context"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

func TestEndingKeepsBackWhatGigsInProgressCanStillEarn(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	campaign := f.mustCreate(t)
	f.mustFund(t, campaign.ID, 5000, "first")
	if _, err := f.campaigns.ChangeCampaignStatus(ctx, campaign.ID, models.ActionApprove); err != nil {
		t.Fatal(err)
	}
	f.held.set(campaign.ID, 2000)

	ended, err := f.campaigns.ChangeCampaignStatus(ctx, campaign.ID, models.ActionEnd)
	if err != nil {
		t.Fatal(err)
	}
	if ended.Status != models.StatusEnded || ended.BudgetPaise != 2000 || ended.RefundedAt != nil {
		t.Fatalf("ended = status %s, budget %d, refundedAt %v; want ended, 2000 kept back, not yet refunded", ended.Status, ended.BudgetPaise, ended.RefundedAt)
	}
	if got := f.brandCashBalance(t); got != -2000 {
		t.Fatalf("brand cash = %d, want -2000: all but the held 2000 went back", got)
	}

	if _, err := f.campaigns.RefundEndedCampaigns(ctx, 1000); err != nil {
		t.Fatal(err)
	}
	if got, _ := f.campaigns.GetCampaign(ctx, campaign.ID); got.BudgetPaise != 2000 || got.RefundedAt != nil {
		t.Fatalf("while gigs are in progress: budget %d, refundedAt %v; want 2000 still kept back", got.BudgetPaise, got.RefundedAt)
	}

	// One gig completes and is paid, the other expires unfinished.
	f.spendBudget(t, campaign.BudgetAccountID, 1000)
	f.held.set(campaign.ID, 0)
	if _, err := f.campaigns.RefundEndedCampaigns(ctx, 1000); err != nil {
		t.Fatal(err)
	}
	if _, err := f.campaigns.RefundEndedCampaigns(ctx, 1000); err != nil {
		t.Fatal(err)
	}
	got, err := f.campaigns.GetCampaign(ctx, campaign.ID)
	if err != nil || got.BudgetPaise != 0 || got.RefundedAt == nil {
		t.Fatalf("after the gigs: budget %d, refundedAt %v, err %v; want 0 left and refunded", got.BudgetPaise, got.RefundedAt, err)
	}
	if cash := f.brandCashBalance(t); cash != -1000 {
		t.Fatalf("brand cash = %d, want -1000: the brand pays only for the completed gig", cash)
	}
	if n := f.ledgerTransactions(t, campaign.ID, models.LedgerKindRefundCampaign); n != 2 {
		t.Fatalf("refund transactions = %d, want 2: one at end, one for what was held back", n)
	}
}

func TestEndingRefundsNothingWhenGigsInProgressHoldItAll(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	campaign := f.mustCreate(t)
	f.mustFund(t, campaign.ID, 1000, "first")
	if _, err := f.campaigns.ChangeCampaignStatus(ctx, campaign.ID, models.ActionApprove); err != nil {
		t.Fatal(err)
	}
	f.held.set(campaign.ID, 1000)

	ended, err := f.campaigns.ChangeCampaignStatus(ctx, campaign.ID, models.ActionEnd)
	if err != nil {
		t.Fatal(err)
	}
	if ended.BudgetPaise != 1000 || ended.RefundedAt != nil {
		t.Fatalf("ended = budget %d, refundedAt %v; want all 1000 kept back", ended.BudgetPaise, ended.RefundedAt)
	}
	if n := f.ledgerTransactions(t, campaign.ID, models.LedgerKindRefundCampaign); n != 0 {
		t.Fatalf("refund transactions = %d, want 0 while everything is held", n)
	}

	f.held.set(campaign.ID, 0)
	refunded, err := f.campaigns.RefundEndedCampaigns(ctx, 1000)
	if err != nil || refunded < 1 {
		t.Fatalf("refunded %d, err %v; want this campaign refunded", refunded, err)
	}
	if got, _ := f.campaigns.GetCampaign(ctx, campaign.ID); got.BudgetPaise != 0 || got.RefundedAt == nil {
		t.Fatalf("after the gig expired: budget %d, refundedAt %v; want 0 and refunded", got.BudgetPaise, got.RefundedAt)
	}
	if cash := f.brandCashBalance(t); cash != 0 {
		t.Fatalf("brand cash = %d, want 0", cash)
	}
}
