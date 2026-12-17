package services_test

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

func TestOpenDeliveriesHoldBudgetUntilTheyExpire(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.mustServingCampaign(t, campaignTerms{fundPaise: 2 * testPricePaise})
	d := f.decisioning(3, 0)
	ask := func(r models.Requester) models.Decision {
		t.Helper()
		decision, err := d.Decide(ctx, r, models.AdRequest{PlacementID: f.placementID})
		if err != nil {
			t.Fatal(err)
		}
		return decision
	}

	first := ask(f.requester)
	second := ask(f.mustRequester(t, "user-2"))
	third := f.mustRequester(t, "user-3")
	if len(first.Gigs) != 1 || len(second.Gigs) != 1 {
		t.Fatalf("budget for two: got %d and %d gigs", len(first.Gigs), len(second.Gigs))
	}
	if got := ask(third); len(got.Gigs) != 0 || got.EmptyReason != models.EmptyReasonNoGigs {
		t.Fatalf("third user while both are held: %+v", got)
	}
	f.expire(t, first.ID)
	if got := ask(third); len(got.Gigs) != 1 {
		t.Fatalf("third user after a hold expired: %+v", got)
	}
}

func TestAskingAgainShowsTheSameOpenDelivery(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	campaign := f.mustServingCampaign(t, campaignTerms{fundPaise: testPricePaise, rewardCredits: 4})
	d := f.decisioning(3, 0)
	first, err := d.Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID})
	if err != nil || len(first.Gigs) != 1 {
		t.Fatalf("first: %+v, %v", first, err)
	}
	// The budget covers one engagement and this user holds it, so only the
	// same delivery can come back.
	again, err := d.Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID})
	if err != nil || len(again.Gigs) != 1 {
		t.Fatalf("again: %+v, %v", again, err)
	}
	if again.Gigs[0].DeliveryToken != first.Gigs[0].DeliveryToken || !again.Gigs[0].DeliveryExpiresAt.Equal(first.Gigs[0].DeliveryExpiresAt) {
		t.Fatal("want the same delivery shown again")
	}
	var deliveries, offered int
	err = f.pool.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM deliveries WHERE campaign_id = $1),
		       (SELECT count(*) FROM ad_decision_gigs WHERE decision_id IN ($2, $3))`,
		campaign.ID, first.ID, again.ID).Scan(&deliveries, &offered)
	if err != nil || deliveries != 1 || offered != 2 {
		t.Fatalf("%d deliveries and %d offers logged, %v; want 1 and 2", deliveries, offered, err)
	}
}

func TestConcurrentRequestsNeverHoldTheSameBudgetTwice(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.mustServingCampaign(t, campaignTerms{fundPaise: testPricePaise})
	d := f.decisioning(3, 0)
	requesters := make([]models.Requester, 6)
	for i := range requesters {
		requesters[i] = f.mustRequester(t, fmt.Sprintf("racer-%d", i))
	}
	var wg sync.WaitGroup
	gigs := make([]int, len(requesters))
	errs := make([]error, len(requesters))
	for i, r := range requesters {
		wg.Add(1)
		go func() {
			defer wg.Done()
			decision, err := d.Decide(ctx, r, models.AdRequest{PlacementID: f.placementID})
			gigs[i], errs[i] = len(decision.Gigs), err
		}()
	}
	wg.Wait()
	total := 0
	for i := range requesters {
		if errs[i] != nil {
			t.Fatal(errs[i])
		}
		total += gigs[i]
	}
	if total != 1 {
		t.Fatalf("%d users were offered a budget that covers one", total)
	}
}

func TestSandboxSessionsHoldNothing(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.mustServingCampaign(t, campaignTerms{fundPaise: testPricePaise})
	d := f.decisioning(3, 0)
	live, err := d.Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID})
	if err != nil || len(live.Gigs) != 1 {
		t.Fatalf("live: %+v, %v", live, err)
	}
	sandbox, err := d.Decide(ctx, f.mustSandboxRequester(t, "tester"), models.AdRequest{PlacementID: f.placementID})
	if err != nil || len(sandbox.Gigs) != 1 {
		t.Fatalf("sandbox while live holds the budget: %+v, %v; want a gig", sandbox, err)
	}
	f.expire(t, live.ID)
	other, err := d.Decide(ctx, f.mustRequester(t, "user-2"), models.AdRequest{PlacementID: f.placementID})
	if err != nil || len(other.Gigs) != 1 {
		t.Fatalf("live after the live hold expired: %+v, %v; the sandbox gig must hold nothing", other, err)
	}
}
