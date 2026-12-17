package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/services"
)

func TestAHeldDeliveryKeepsItsBudgetAfterItExpires(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.mustServingCampaign(t, campaignTerms{fundPaise: testPricePaise})
	d := f.decisioning(3, 0)
	first := must(d.Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID}))(t)
	delivery := must(d.VerifyDelivery(ctx, first.Gigs[0].DeliveryToken, f.requester, time.Now()))(t)
	inTx(t, f, func(tx pgx.Tx) error { return d.HoldDelivery(ctx, tx, delivery.ID, time.Now().Add(time.Hour)) })
	f.expire(t, first.ID)

	other := f.mustRequester(t, "user-2")
	if got := must(d.Decide(ctx, other, models.AdRequest{PlacementID: f.placementID}))(t); len(got.Gigs) != 0 {
		t.Fatalf("the held budget was offered again: %+v", got)
	}
}

func TestCompleteDeliveryOnceAndWithinTheDailyCaps(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.mustServingCampaign(t, campaignTerms{})
	f.mustServingCampaign(t, campaignTerms{})
	d := f.decisioningWith(func(s *models.Settings) { s.MaxGigs, s.UserCampaignDailyCompletionCap = 2, 1 })
	decision := must(d.Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID, MaxGigs: intPtr(2)}))(t)
	if len(decision.Gigs) != 2 {
		t.Fatalf("got %d gigs, want 2", len(decision.Gigs))
	}
	first := must(d.VerifyDelivery(ctx, decision.Gigs[0].DeliveryToken, f.requester, time.Now()))(t)
	second := must(d.VerifyDelivery(ctx, decision.Gigs[1].DeliveryToken, f.requester, time.Now()))(t)

	complete := func(d *services.Decisioning, delivery models.Delivery) error {
		tx := must(f.pool.Begin(ctx))(t)
		defer tx.Rollback(ctx) //nolint:errcheck
		if err := d.CompleteDelivery(ctx, tx, delivery, time.Now()); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}
	if err := complete(d, first); err != nil {
		t.Fatal(err)
	}
	if err := complete(d, first); !errors.Is(err, models.ErrDailyCapReached) {
		t.Fatalf("same campaign again at its cap of 1: %v", err)
	}
	roomy := f.decisioningWith(func(s *models.Settings) {})
	if err := complete(roomy, first); !errors.Is(err, models.ErrDeliveryCompleted) {
		t.Fatalf("completed twice: %v", err)
	}
	strict := f.decisioningWith(func(s *models.Settings) { s.UserDailyCompletionCap = 1 })
	if err := complete(strict, second); !errors.Is(err, models.ErrDailyCapReached) {
		t.Fatalf("past the daily cap of 1: %v", err)
	}
	if err := complete(roomy, second); err != nil {
		t.Fatal(err)
	}
}

func inTx(t *testing.T, f fixture, fn func(pgx.Tx) error) {
	t.Helper()
	if err := pgx.BeginFunc(context.Background(), f.pool, fn); err != nil {
		t.Fatal(err)
	}
}
