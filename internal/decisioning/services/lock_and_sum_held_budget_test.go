package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/services"
)

func TestHeldBudgetIsWhatOpenDeliveriesCanStillEarn(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	campaign := f.mustServingCampaign(t, campaignTerms{fundPaise: 3 * testPricePaise})
	d := f.decisioning(3, 0)
	heldNow := func() int64 {
		t.Helper()
		var held int64
		err := pgx.BeginFunc(ctx, f.pool, func(tx pgx.Tx) error {
			var err error
			held, err = services.LockAndSumHeldBudget(ctx, tx, campaign.ID, time.Now())
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return held
	}
	if got := heldNow(); got != 0 {
		t.Fatalf("held before any offer = %d, want 0", got)
	}
	first, err := d.Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID})
	if err != nil || len(first.Gigs) != 1 {
		t.Fatalf("first: %+v, %v", first, err)
	}
	if _, err := d.Decide(ctx, f.mustRequester(t, "user-2"), models.AdRequest{PlacementID: f.placementID}); err != nil {
		t.Fatal(err)
	}
	if got := heldNow(); got != 2*testPricePaise {
		t.Fatalf("held with two open deliveries = %d, want %d", got, 2*testPricePaise)
	}
	f.expire(t, first.ID)
	if got := heldNow(); got != testPricePaise {
		t.Fatalf("held after one expired = %d, want %d", got, testPricePaise)
	}
}
