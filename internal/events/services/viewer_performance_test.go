package services_test

import (
	"context"
	"strings"
	"testing"
	"time"

	decisioningmodels "github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestViewerPerformanceCountsEachStepOfTheFunnel(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	events := f.events(nil)

	viewed := event(1, models.EventGigImpression)
	viewed.DeliveryToken = f.mustDeliveryToken(t, f.requester)
	must(events.IngestBatch(ctx, f.requester, []models.Event{viewed}))(t)
	campaignID := f.campaignOfEvents(t, f.requester.SessionID)
	f.mustEngagement(t, deliveryOf(viewed.DeliveryToken), "verified")
	f.mustEngagement(t, f.mustDelivery(t, f.mustRequester(t, "user-2")), "started")
	f.mustEngagement(t, f.mustDelivery(t, f.mustRequester(t, "user-3")), "reversed")
	f.mustEngagement(t, f.mustDelivery(t, f.mustRequester(t, "user-4")), "rejected")
	now := time.Now()
	must(events.RollUpEvents(ctx, now, time.Hour))(t)

	today := utcDate(now)
	filter := models.SummaryFilter{From: today, To: today, AppID: f.requester.AppID}
	counts := models.PerformanceCounts{Served: 4, Impressions: 1, Starts: 4, Verified: 1, Reversed: 1, Rejected: 1, SpentPaise: 1000}
	row := models.DailyPerformance{Day: today, PublisherID: f.requester.PublisherID, AppID: f.requester.AppID, AppName: "Shoply Android", Environment: "live", CampaignID: campaignID, CampaignName: "Mango Fizz launch", Counts: counts}

	view := func(v models.Viewer, filter models.SummaryFilter) models.PerformanceReport {
		t.Helper()
		report, err := events.ViewerPerformance(ctx, v, filter)
		if err != nil {
			t.Fatal(err)
		}
		return report
	}
	for _, viewer := range []models.Viewer{{}, {BrandID: f.brandID}} {
		report := view(viewer, filter)
		assertPerformance(t, report.Rows, []models.DailyPerformance{row})
		if report.Totals != counts || !report.ShowMoney {
			t.Errorf("viewer %+v: totals %+v, show money %v; want %+v, true", viewer, report.Totals, report.ShowMoney, counts)
		}
	}

	// A publisher sees the funnel but not what the brand paid.
	report := view(models.Viewer{PublisherID: f.requester.PublisherID}, filter)
	unpaid := row
	unpaid.Counts.SpentPaise = 0
	assertPerformance(t, report.Rows, []models.DailyPerformance{unpaid})
	if report.ShowMoney || report.Totals.SpentPaise != 0 {
		t.Errorf("publisher report shows money: %+v", report)
	}

	otherBrand := filter
	otherBrand.BrandID = f.brandID
	assertPerformance(t, view(models.Viewer{BrandID: "brd_someone_else"}, otherBrand).Rows, nil)
	otherPublisher := filter
	otherPublisher.PublisherID = f.requester.PublisherID
	assertPerformance(t, view(models.Viewer{PublisherID: "pub_someone_else"}, otherPublisher).Rows, nil)
}

func TestViewerPerformanceChecksTheFilter(t *testing.T) {
	f := newFixture(t)
	today := utcDate(time.Now())
	_, err := f.events(nil).ViewerPerformance(context.Background(), models.Viewer{}, models.SummaryFilter{From: today, To: today.AddDate(0, 0, -1)})
	if err != models.ErrInvalidSummaryRange {
		t.Fatalf("err = %v, want %v", err, models.ErrInvalidSummaryRange)
	}
}

// mustDelivery returns the id of the delivery decisioning makes for r from
// the campaigns already running.
func (f fixture) mustDelivery(t *testing.T, r models.Requester) string {
	t.Helper()
	decision := must(f.decisioning.Decide(context.Background(), decisioningmodels.Requester{
		SessionID: r.SessionID, PartnerUserID: r.PartnerUserID, PublisherID: r.PublisherID, AppID: r.AppID, Environment: r.Environment,
	}, decisioningmodels.AdRequest{PlacementID: f.placementID}))(t)
	if len(decision.Gigs) != 1 {
		t.Fatalf("decision offered %d gigs, want 1", len(decision.Gigs))
	}
	return deliveryOf(decision.Gigs[0].DeliveryToken)
}

func deliveryOf(token string) string {
	id, _, _ := strings.Cut(token, ".")
	return id
}

// mustEngagement starts an engagement for the delivery and leaves it started,
// verified, or verified and then reversed.
func (f fixture) mustEngagement(t *testing.T, deliveryID, state string) {
	t.Helper()
	ctx := context.Background()
	id := "eng_" + strings.TrimPrefix(deliveryID, "dlv_")
	if _, err := f.pool.Exec(ctx, `
		INSERT INTO engagements (id, delivery_id, campaign_id, partner_user_id, publisher_id, app_id, environment,
		                         device_id_hash, price_paise, reward_credits, started_at, start_token_expires_at)
		SELECT $1, id, campaign_id, partner_user_id, publisher_id, app_id, environment, 'hash',
		       price_paise, reward_credits, now(), now() + interval '1 day'
		FROM deliveries WHERE id = $2`, id, deliveryID); err != nil {
		t.Fatal(err)
	}
	if state == "started" {
		return
	}
	if state == "rejected" {
		if _, err := f.pool.Exec(ctx, `
			UPDATE engagements SET status = 'rejected', completed_at = now(), rejection_reason = 'too_fast' WHERE id = $1`, id); err != nil {
			t.Fatal(err)
		}
		return
	}
	if _, err := f.pool.Exec(ctx, `
		UPDATE engagements SET status = 'verified', completed_at = now(), credits_earned = reward_credits, balance_credits_after = reward_credits
		WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if state == "reversed" {
		if _, err := f.pool.Exec(ctx, `UPDATE engagements SET reversed_at = now(), reversal_reason = 'mistake' WHERE id = $1`, id); err != nil {
			t.Fatal(err)
		}
	}
}

func assertPerformance(t *testing.T, got, want []models.DailyPerformance) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d rows %+v, want %d %+v", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d:\n got %+v\nwant %+v", i, got[i], want[i])
		}
	}
}
