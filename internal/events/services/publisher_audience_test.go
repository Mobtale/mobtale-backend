package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestPublisherAudienceCountsDistinctUsers(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	events := f.events(nil)

	first := deliveryOf(f.mustDeliveryToken(t, f.requester))
	f.mustEngagement(t, first, "verified")
	f.mustEngagement(t, f.mustSecondDelivery(t, first), "verified")
	f.mustEngagement(t, f.mustDelivery(t, f.mustRequester(t, "user-2")), "started")
	f.mustDelivery(t, f.mustRequester(t, "user-3"))
	f.mustRequester(t, "user-4")
	f.mustRequester(t, "user-4")

	today := utcDate(time.Now())
	report := must(events.PublisherAudience(ctx, f.requester.PublisherID, models.SummaryFilter{From: today, To: today}))(t)
	want := models.AudienceTotals{UsersReached: 3, UsersStarted: 2, UsersVerified: 1, RepeatUsers: 1, Verified: 2, ActiveUsers: 4}
	if report.Totals != want {
		t.Fatalf("totals %+v, want %+v", report.Totals, want)
	}
	if len(report.Days) != 1 || report.Days[0].UsersReached != 3 || report.Days[0].UsersVerified != 1 || report.Days[0].ActiveUsers != 4 || !report.Days[0].Day.Equal(today) {
		t.Fatalf("days %+v", report.Days)
	}
	other := must(events.PublisherAudience(ctx, "pub_someone_else", models.SummaryFilter{From: today, To: today}))(t)
	if other.Totals != (models.AudienceTotals{}) || len(other.Days) != 0 {
		t.Fatalf("another publisher sees %+v", other)
	}
}

// mustSecondDelivery copies a delivery as the second gig of the same
// decision, so the same user can engage twice.
func (f fixture) mustSecondDelivery(t *testing.T, deliveryID string) string {
	t.Helper()
	id := deliveryID + "_2"
	if _, err := f.pool.Exec(context.Background(), `
		INSERT INTO deliveries (id, decision_id, campaign_id, partner_user_id, publisher_id, app_id, placement_id, environment,
		                        rank, price_paise, reward_credits, expires_at)
		SELECT $1, decision_id, campaign_id, partner_user_id, publisher_id, app_id, placement_id, environment,
		       rank + 1, price_paise, reward_credits, expires_at
		FROM deliveries WHERE id = $2`, id, deliveryID); err != nil {
		t.Fatal(err)
	}
	return id
}
