package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestPublisherDeliveryCountsRequestsFillsAndServedGigs(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	events := f.events(nil)

	f.mustDeliveryToken(t, f.requester)
	f.mustDelivery(t, f.mustRequester(t, "user-2"))
	if _, err := f.pool.Exec(ctx, `
		INSERT INTO ad_decisions (id, session_id, partner_user_id, publisher_id, app_id, placement_id, environment, max_gigs, candidate_count, empty_reason)
		SELECT 'dec_empty_' || substr(md5(random()::text), 1, 12), session_id, partner_user_id, publisher_id, app_id, placement_id, environment, 3, 0, 'NO_GIGS'
		FROM ad_decisions WHERE publisher_id = $1 LIMIT 1`, f.requester.PublisherID); err != nil {
		t.Fatal(err)
	}

	today := utcDate(time.Now())
	report := must(events.PublisherDelivery(ctx, f.requester.PublisherID, models.SummaryFilter{From: today, To: today, PublisherID: "pub_someone_else"}))(t)
	want := models.DeliveryCounts{Requests: 3, Filled: 2, NoGigs: 1, Served: 2}
	if len(report.Rows) != 1 || report.Totals != want {
		t.Fatalf("rows %+v, totals %+v; want one row and %+v", report.Rows, report.Totals, want)
	}
	row := report.Rows[0]
	if row.AppName != "Shoply Android" || row.PlacementID != f.placementID || row.PlacementName != "Earn tab" || row.Environment != "live" {
		t.Fatalf("row %+v", row)
	}
	if other := must(events.PublisherDelivery(ctx, "pub_someone_else", models.SummaryFilter{From: today, To: today}))(t); len(other.Rows) != 0 {
		t.Fatalf("another publisher sees %+v", other.Rows)
	}
	if _, err := events.PublisherDelivery(ctx, f.requester.PublisherID, models.SummaryFilter{From: today, To: today, Environment: "prod"}); err != models.ErrInvalidEnvironment {
		t.Fatalf("bad environment: %v", err)
	}
}
