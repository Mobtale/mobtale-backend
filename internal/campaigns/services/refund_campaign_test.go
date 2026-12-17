package services_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestEndingRefundsWhatIsLeftToTheBrand(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	campaign := f.mustCreate(t)
	f.mustFund(t, campaign.ID, 5000, "first")
	if _, err := f.campaigns.ChangeCampaignStatus(ctx, campaign.ID, models.ActionApprove); err != nil {
		t.Fatal(err)
	}
	f.spendBudget(t, campaign.BudgetAccountID, 1200)

	ended, err := f.campaigns.ChangeCampaignStatus(ctx, campaign.ID, models.ActionEnd)
	if err != nil {
		t.Fatal(err)
	}
	if ended.Status != models.StatusEnded || ended.BudgetPaise != 0 || ended.RefundedAt == nil || ended.EndedAt == nil {
		t.Fatalf("ended = status %s, budget %d, refundedAt %v, endedAt %v; want ended, 0, both set", ended.Status, ended.BudgetPaise, ended.RefundedAt, ended.EndedAt)
	}
	if got := f.brandCashBalance(t); got != -1200 {
		t.Fatalf("brand cash = %d, want -1200 (owes only what was spent)", got)
	}
	if ended.SpentTodayPaise != 1200 {
		t.Fatalf("spent today = %d, want 1200: the refund is not spending", ended.SpentTodayPaise)
	}
	if _, err := f.campaigns.FundCampaign(ctx, campaign.ID, 100, "after-end"); !errors.Is(err, models.ErrStatusConflict) {
		t.Fatalf("fund after end: err = %v, want ErrStatusConflict", err)
	}
	if n := f.ledgerTransactions(t, campaign.ID, models.LedgerKindRefundCampaign); n != 1 {
		t.Fatalf("refund transactions = %d, want 1", n)
	}
}

func TestEndingAnUnfundedDraftMarksItRefundedWithoutMovingMoney(t *testing.T) {
	f := newFixture(t)
	campaign := f.mustCreate(t)
	ended, err := f.campaigns.ChangeCampaignStatus(context.Background(), campaign.ID, models.ActionEnd)
	if err != nil || ended.RefundedAt == nil {
		t.Fatalf("ended = %+v, err %v; want refundedAt set", ended, err)
	}
	if n := f.ledgerTransactions(t, campaign.ID, models.LedgerKindRefundCampaign); n != 0 {
		t.Fatalf("refund transactions = %d, want 0 for an empty budget", n)
	}
}

func TestEndIsUndoneWhenTheRefundCannotBePosted(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	campaign := f.mustCreate(t)
	f.mustFund(t, campaign.ID, 3000, "k")
	// Something else already holds this campaign's refund key, so the ledger
	// refuses the refund.
	f.spendBudgetWithKey(t, campaign.BudgetAccountID, 1, rules.RefundIdempotencyKey(campaign.ID))

	if _, err := f.campaigns.ChangeCampaignStatus(ctx, campaign.ID, models.ActionEnd); err == nil {
		t.Fatal("end succeeded although its refund could not be posted")
	}
	got, err := f.campaigns.GetCampaign(ctx, campaign.ID)
	if err != nil || got.Status != models.StatusDraft || got.RefundedAt != nil || got.BudgetPaise != 2999 {
		t.Fatalf("after the failed end: status %s, refundedAt %v, budget %d, err %v; want it untouched", got.Status, got.RefundedAt, got.BudgetPaise, err)
	}
}

func TestFundsRacingAnEndNeverLeaveMoneyInTheBudget(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	campaign := f.mustCreate(t)
	f.mustFund(t, campaign.ID, 1000, "seed")

	var wg sync.WaitGroup
	for i := range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := f.campaigns.FundCampaign(ctx, campaign.ID, 100, "race-"+string(rune('a'+i)))
			if err != nil && !errors.Is(err, models.ErrStatusConflict) {
				t.Error(err)
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		if _, err := f.campaigns.ChangeCampaignStatus(ctx, campaign.ID, models.ActionEnd); err != nil {
			t.Error(err)
		}
	}()
	wg.Wait()

	got, err := f.campaigns.GetCampaign(ctx, campaign.ID)
	if err != nil || got.Status != models.StatusEnded || got.BudgetPaise != 0 {
		t.Fatalf("after the race: status %s, budget %d, err %v; want ended with 0 left", got.Status, got.BudgetPaise, err)
	}
	if cash := f.brandCashBalance(t); cash != 0 {
		t.Fatalf("brand cash = %d, want 0: every fund that landed was refunded", cash)
	}
}
