package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

func TestEndExpiredCampaignsEndsAndRefundsOnlyPastOnes(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	input := f.validInput()
	later := time.Now().Add(time.Hour)
	input.EndsAt = &later
	expired, err := f.campaigns.CreateCampaign(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	stillRunning, err := f.campaigns.CreateCampaign(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	f.mustFund(t, expired.ID, 2500, "k")
	f.mustFund(t, stillRunning.ID, 2500, "k")
	if _, err := f.campaigns.ChangeCampaignStatus(ctx, expired.ID, models.ActionApprove); err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(ctx, `UPDATE campaigns SET ends_at = now() - interval '1 second' WHERE id = $1`, expired.ID); err != nil {
		t.Fatal(err)
	}

	if _, err := f.campaigns.EndExpiredCampaigns(ctx, 1000); err != nil {
		t.Fatal(err)
	}
	gotExpired, _ := f.campaigns.GetCampaign(ctx, expired.ID)
	if gotExpired.Status != models.StatusEnded || gotExpired.BudgetPaise != 0 || gotExpired.RefundedAt == nil {
		t.Fatalf("expired = status %s, budget %d, refundedAt %v; want ended and refunded", gotExpired.Status, gotExpired.BudgetPaise, gotExpired.RefundedAt)
	}
	gotRunning, _ := f.campaigns.GetCampaign(ctx, stillRunning.ID)
	if gotRunning.Status != models.StatusDraft || gotRunning.BudgetPaise != 2500 {
		t.Fatalf("still running = status %s, budget %d; want untouched", gotRunning.Status, gotRunning.BudgetPaise)
	}
	if cash := f.brandCashBalance(t); cash != -2500 {
		t.Fatalf("brand cash = %d, want -2500", cash)
	}
}
