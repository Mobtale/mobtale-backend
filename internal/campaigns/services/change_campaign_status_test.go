package services_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

func TestCampaignLifecycle(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	campaign := f.mustCreate(t)
	change := func(action string) (models.Campaign, error) {
		return f.campaigns.ChangeCampaignStatus(ctx, campaign.ID, action)
	}

	if _, err := change(models.ActionApprove); !errors.Is(err, models.ErrBudgetTooLow) {
		t.Fatalf("approve unfunded: err = %v, want ErrBudgetTooLow", err)
	}
	f.mustFund(t, campaign.ID, testPricePaise-1, "short")
	if _, err := change(models.ActionApprove); !errors.Is(err, models.ErrBudgetTooLow) {
		t.Fatalf("approve one paisa short: err = %v, want ErrBudgetTooLow", err)
	}
	f.mustFund(t, campaign.ID, 1, "top-up")

	steps := []struct{ action, want string }{
		{models.ActionApprove, models.StatusActive},
		{models.ActionPause, models.StatusPaused},
		{models.ActionResume, models.StatusActive},
		{models.ActionEnd, models.StatusEnded},
	}
	for _, step := range steps {
		got, err := change(step.action)
		if err != nil || got.Status != step.want {
			t.Fatalf("%s: status %q, err %v, want %s", step.action, got.Status, err, step.want)
		}
	}
	for _, action := range []string{models.ActionApprove, models.ActionResume, models.ActionPause, models.ActionEnd} {
		if _, err := change(action); !errors.Is(err, models.ErrStatusConflict) {
			t.Errorf("%s after end: err = %v, want ErrStatusConflict", action, err)
		}
	}

	var approvedAt, endedAt *string
	if err := f.pool.QueryRow(ctx, `SELECT approved_at::text, ended_at::text FROM campaigns WHERE id = $1`, campaign.ID).Scan(&approvedAt, &endedAt); err != nil {
		t.Fatal(err)
	}
	if approvedAt == nil || endedAt == nil {
		t.Fatalf("approved_at = %v, ended_at = %v, want both set", approvedAt, endedAt)
	}
}

func TestResumeNeedsBudget(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	campaign := f.mustCreate(t)
	f.mustFund(t, campaign.ID, testPricePaise, "k")
	for _, action := range []string{models.ActionApprove, models.ActionPause} {
		if _, err := f.campaigns.ChangeCampaignStatus(ctx, campaign.ID, action); err != nil {
			t.Fatal(err)
		}
	}
	f.spendBudget(t, campaign.BudgetAccountID, testPricePaise)
	if _, err := f.campaigns.ChangeCampaignStatus(ctx, campaign.ID, models.ActionResume); !errors.Is(err, models.ErrBudgetTooLow) {
		t.Fatalf("resume with no budget: err = %v, want ErrBudgetTooLow", err)
	}
}

func TestConcurrentApprovalsChangeStatusOnce(t *testing.T) {
	f := newFixture(t)
	campaign := f.mustCreate(t)
	f.mustFund(t, campaign.ID, testPricePaise, "k")

	var approved, conflicts atomic.Int32
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := f.campaigns.ChangeCampaignStatus(context.Background(), campaign.ID, models.ActionApprove)
			switch {
			case err == nil:
				approved.Add(1)
			case errors.Is(err, models.ErrStatusConflict):
				conflicts.Add(1)
			default:
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if approved.Load() != 1 || conflicts.Load() != 7 {
		t.Fatalf("approved %d, conflicts %d, want 1 and 7", approved.Load(), conflicts.Load())
	}
}
