package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

func TestDecideOffersRankedGigsAndLogsThem(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	cheaper := f.mustServingCampaign(t, campaignTerms{pricePaise: 1000, rewardCredits: 4})
	dearer := f.mustServingCampaign(t, campaignTerms{pricePaise: 2000, rewardCredits: 9})

	before := time.Now().Truncate(time.Second)
	decision, err := f.decisioning(3, 0).Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID})
	if err != nil {
		t.Fatal(err)
	}
	if len(decision.Gigs) != 2 || decision.EmptyReason != "" || decision.RetryAt != nil {
		t.Fatalf("got %+v, want two gigs", decision)
	}
	first, second := decision.Gigs[0], decision.Gigs[1]
	if first.Candidate.CampaignID != dearer.ID || second.Candidate.CampaignID != cheaper.ID {
		t.Fatalf("order %s, %s; want the higher price first", first.Candidate.CampaignID, second.Candidate.CampaignID)
	}
	if first.BrandName != "Mango Fizz" || first.Candidate.RewardCredits != 9 || first.EstimatedDurationSeconds != 16 {
		t.Fatalf("gig details wrong: %+v", first)
	}
	if first.DeliveryExpiresAt.Before(before.Add(testDeliveryTTL)) || first.DeliveryExpiresAt.After(time.Now().Add(testDeliveryTTL)) {
		t.Fatalf("expires %v, want about %v from now", first.DeliveryExpiresAt, testDeliveryTTL)
	}

	var maxGigs, candidates int
	var emptyReason *string
	err = f.pool.QueryRow(ctx, `SELECT max_gigs, candidate_count, empty_reason FROM ad_decisions WHERE id = $1`, decision.ID).
		Scan(&maxGigs, &candidates, &emptyReason)
	if err != nil || maxGigs != 3 || candidates != 2 || emptyReason != nil {
		t.Fatalf("decision log: max %d, candidates %d, empty %v, err %v", maxGigs, candidates, emptyReason, err)
	}
	rows, err := f.pool.Query(ctx, `
		SELECT campaign_id, rank, price_paise, reward_credits, partner_user_id, placement_id, environment
		FROM deliveries WHERE decision_id = $1 ORDER BY rank`, decision.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	type logged struct {
		campaignID, partnerUserID, placementID, environment string
		rank                                                int
		pricePaise, rewardCredits                           int64
	}
	var got []logged
	for rows.Next() {
		var l logged
		if err := rows.Scan(&l.campaignID, &l.rank, &l.pricePaise, &l.rewardCredits, &l.partnerUserID, &l.placementID, &l.environment); err != nil {
			t.Fatal(err)
		}
		got = append(got, l)
	}
	want := []logged{
		{dearer.ID, f.requester.PartnerUserID, f.placementID, "live", 1, 2000, 9},
		{cheaper.ID, f.requester.PartnerUserID, f.placementID, "live", 2, 1000, 4},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("deliveries logged %+v, want %+v", got, want)
	}
}

func TestDecideHoldsToMaxGigs(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	for range 3 {
		f.mustServingCampaign(t, campaignTerms{})
	}
	asked, err := f.decisioning(3, 0).Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID, MaxGigs: intPtr(1)})
	if err != nil || len(asked.Gigs) != 1 {
		t.Fatalf("asked for 1: %d gigs, %v", len(asked.Gigs), err)
	}
	limited, err := f.decisioning(2, 0).Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID})
	if err != nil || len(limited.Gigs) != 2 {
		t.Fatalf("configured limit 2: %d gigs, %v", len(limited.Gigs), err)
	}
	var candidates int
	if err := f.pool.QueryRow(ctx, `SELECT candidate_count FROM ad_decisions WHERE id = $1`, asked.ID).Scan(&candidates); err != nil || candidates != 3 {
		t.Fatalf("candidate count %d, %v; want all 3 logged", candidates, err)
	}
}

func TestDecideWithNothingToServeSaysNoGigsAndLogsIt(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	before := time.Now().Truncate(time.Second)
	decision, err := f.decisioning(3, 0).Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID})
	if err != nil {
		t.Fatal(err)
	}
	if len(decision.Gigs) != 0 || decision.EmptyReason != models.EmptyReasonNoGigs || decision.RetryAt == nil {
		t.Fatalf("got %+v, want NO_GIGS with a retry time", decision)
	}
	if decision.RetryAt.Before(before.Add(testRetryAfter)) || decision.RetryAt.After(time.Now().Add(testRetryAfter)) {
		t.Fatalf("retry at %v, want about %v from now", decision.RetryAt, testRetryAfter)
	}
	var emptyReason string
	if err := f.pool.QueryRow(ctx, `SELECT empty_reason FROM ad_decisions WHERE id = $1`, decision.ID).Scan(&emptyReason); err != nil || emptyReason != models.EmptyReasonNoGigs {
		t.Fatalf("logged %q, %v", emptyReason, err)
	}
}

// A campaign that has spent all but one engagement of its daily budget is
// ahead of an even spread at any moment before midnight, so it waits unless
// the slack covers the whole day.
func TestDecideSkipsCampaignsAheadOfPace(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	daily := int64(10 * testPricePaise)
	ahead := f.mustServingCampaign(t, campaignTerms{dailyBudgetPaise: &daily})
	f.spend(t, ahead.BudgetAccountID, daily-testPricePaise)

	paced, err := f.decisioning(3, 0).Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID})
	if err != nil || len(paced.Gigs) != 0 || paced.EmptyReason != models.EmptyReasonNoGigs {
		t.Fatalf("with no slack: %+v, %v; want it held back", paced, err)
	}
	slack, err := f.decisioning(3, 10_000).Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID})
	if err != nil || len(slack.Gigs) != 1 {
		t.Fatalf("with a full day of slack: %d gigs, %v; want it served", len(slack.Gigs), err)
	}
}

func TestDecideRejectsBadRequestsAndOtherAppsPlacements(t *testing.T) {
	f := newFixture(t)
	other := newFixture(t)
	f.mustServingCampaign(t, campaignTerms{})
	cases := []struct {
		name string
		req  models.AdRequest
		want error
	}{
		{"no placement", models.AdRequest{PlacementID: " "}, models.ErrInvalidPlacementID},
		{"too many gigs", models.AdRequest{PlacementID: f.placementID, MaxGigs: intPtr(4)}, models.ErrInvalidMaxGigs},
		{"unknown placement", models.AdRequest{PlacementID: "plc_missing"}, models.ErrPlacementNotFound},
		{"another app's placement", models.AdRequest{PlacementID: other.placementID}, models.ErrPlacementNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := f.decisioning(3, 0).Decide(context.Background(), f.requester, tc.req); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestDecideOffersNothingWhileDeliveryIsStopped(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.mustServingCampaign(t, campaignTerms{pricePaise: 1000, rewardCredits: 4})
	settings := models.Settings{
		MaxGigs: 3, DeliveryTTL: testDeliveryTTL, EmptyRetryAfter: testRetryAfter, DayLocation: time.UTC,
		SigningKey: testSigningKey, UserDailyCompletionCap: 100, UserCampaignDailyCompletionCap: 100,
		RateWindow: time.Minute, RequestLimit: 1000,
	}

	before := time.Now().Truncate(time.Second)
	decision, err := f.decisioningControlled(fixedControl{stopped: true}, settings).Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID})
	if err != nil {
		t.Fatal(err)
	}
	if len(decision.Gigs) != 0 || decision.EmptyReason != models.EmptyReasonPaused || decision.RetryAt == nil || decision.RetryAt.Before(before.Add(testRetryAfter)) {
		t.Fatalf("got %+v, want no gigs, PAUSED and a retry about %v away", decision, testRetryAfter)
	}
	var emptyReason string
	var deliveries int
	if err := f.pool.QueryRow(ctx, `SELECT empty_reason, (SELECT count(*) FROM deliveries WHERE decision_id = $1) FROM ad_decisions WHERE id = $1`, decision.ID).
		Scan(&emptyReason, &deliveries); err != nil || emptyReason != models.EmptyReasonPaused || deliveries != 0 {
		t.Fatalf("logged %q with %d deliveries, %v", emptyReason, deliveries, err)
	}

	resumed, err := f.decisioningControlled(fixedControl{}, settings).Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID})
	if err != nil || len(resumed.Gigs) != 1 {
		t.Fatalf("after the stop: %+v, %v", resumed, err)
	}

	broken := errors.New("control down")
	if _, err := f.decisioningControlled(fixedControl{err: broken}, settings).Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID}); !errors.Is(err, broken) {
		t.Fatalf("a control error must fail the request, not serve: %v", err)
	}
}
