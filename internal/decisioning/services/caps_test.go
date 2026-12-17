package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

func TestDailyCompletionCapEndsTheDay(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	for range 3 {
		f.mustServingCampaign(t, campaignTerms{})
	}
	d := f.decisioningWith(func(s *models.Settings) { s.UserDailyCompletionCap, s.MaxGigs = 2, 1 })
	for range 2 {
		decision, err := d.Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID})
		if err != nil || len(decision.Gigs) != 1 {
			t.Fatalf("under the cap: %+v, %v", decision, err)
		}
		f.complete(t, decision.ID)
	}
	capped, err := d.Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID})
	if err != nil {
		t.Fatal(err)
	}
	_, tomorrow := rules.DayBounds(time.Now(), time.UTC)
	if len(capped.Gigs) != 0 || capped.EmptyReason != models.EmptyReasonDailyCapReached || capped.RetryAt == nil || !capped.RetryAt.Equal(tomorrow) {
		t.Fatalf("at the cap: %+v; want DAILY_CAP_REACHED until %v", capped, tomorrow)
	}
	var logged string
	if err := f.pool.QueryRow(ctx, `SELECT empty_reason FROM ad_decisions WHERE id = $1`, capped.ID).Scan(&logged); err != nil || logged != models.EmptyReasonDailyCapReached {
		t.Fatalf("logged %q, %v", logged, err)
	}
	other, err := d.Decide(ctx, f.mustRequester(t, "user-2"), models.AdRequest{PlacementID: f.placementID})
	if err != nil || len(other.Gigs) != 1 {
		t.Fatalf("another user is not capped: %+v, %v", other, err)
	}
}

func TestCampaignCapSkipsCampaignsTheUserCompletedToday(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	done := f.mustServingCampaign(t, campaignTerms{pricePaise: 2000})
	next := f.mustServingCampaign(t, campaignTerms{pricePaise: 1000})
	d := f.decisioningWith(func(s *models.Settings) { s.UserCampaignDailyCompletionCap, s.MaxGigs = 1, 1 })
	first, err := d.Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID})
	if err != nil || len(first.Gigs) != 1 || first.Gigs[0].Candidate.CampaignID != done.ID {
		t.Fatalf("first: %+v, %v", first, err)
	}
	f.complete(t, first.ID)
	second, err := d.Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID})
	if err != nil || len(second.Gigs) != 1 || second.Gigs[0].Candidate.CampaignID != next.ID {
		t.Fatalf("after completing the first campaign: %+v, %v; want the other one", second, err)
	}
}

func TestBlockedBrandsAreNotOffered(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.mustServingCampaign(t, campaignTerms{})
	d := f.decisioning(3, 0)
	if _, err := f.tenancy.BlockBrand(ctx, f.requester.PublisherID, f.brandID); err != nil {
		t.Fatal(err)
	}
	blocked, err := d.Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID})
	if err != nil || len(blocked.Gigs) != 0 {
		t.Fatalf("blocked brand: %+v, %v", blocked, err)
	}
	if _, err := f.tenancy.UnblockBrand(ctx, f.requester.PublisherID, f.brandID); err != nil {
		t.Fatal(err)
	}
	unblocked, err := d.Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID})
	if err != nil || len(unblocked.Gigs) != 1 {
		t.Fatalf("unblocked brand: %+v, %v", unblocked, err)
	}
}

func TestAdRequestsAreRateLimitedPerUser(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	d := f.decisioningWith(func(s *models.Settings) { s.RequestLimit = 2 })
	for range 2 {
		if _, err := d.Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID}); err != nil {
			t.Fatal(err)
		}
	}
	_, err := d.Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID})
	var limited models.RateLimitedError
	if !errors.As(err, &limited) || limited.RetryAfter <= 0 || limited.RetryAfter > time.Minute {
		t.Fatalf("third request: %v; want rate limited within a minute", err)
	}
	var logged int
	if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM ad_decisions WHERE partner_user_id = $1`, f.requester.PartnerUserID).Scan(&logged); err != nil || logged != 2 {
		t.Fatalf("logged %d requests, %v; a refused request is not logged", logged, err)
	}
	if _, err := d.Decide(ctx, f.mustRequester(t, "user-2"), models.AdRequest{PlacementID: f.placementID}); err != nil {
		t.Fatalf("another user is not limited: %v", err)
	}
}
