package services_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestPublisherEarningsReadTheShareTheLedgerBooked(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	events := f.events(nil)

	kept := deliveryOf(f.mustDeliveryToken(t, f.requester))
	f.mustEngagement(t, kept, "verified")
	f.mustPublisherShare(t, kept, 300)
	reversed := f.mustDelivery(t, f.mustRequester(t, "user-2"))
	f.mustEngagement(t, reversed, "reversed")
	f.mustPublisherShare(t, reversed, 300)
	f.mustEngagement(t, f.mustDelivery(t, f.mustRequester(t, "user-3")), "started")

	today := utcDate(time.Now())
	report := must(events.PublisherEarnings(ctx, f.requester.PublisherID, models.SummaryFilter{From: today, To: today}))(t)
	want := models.EarningsCounts{Verified: 1, Reversed: 1, EarnedPaise: 300, ReversedPaise: 300}
	if len(report.Rows) != 1 || report.Totals != want {
		t.Fatalf("rows %+v, totals %+v; want one row and %+v", report.Rows, report.Totals, want)
	}
	row := report.Rows[0]
	if row.PlacementName != "Earn tab" || row.CampaignName != "Mango Fizz launch" || row.BrandName != "Mango Fizz" || row.AppName != "Shoply Android" {
		t.Fatalf("row %+v", row)
	}
	if report.Impressions != 0 {
		t.Errorf("impressions %d with none sent", report.Impressions)
	}
	if len(report.Days) != 1 || report.Days[0].Counts != want || len(report.Placements) != 1 || report.Placements[0].PlacementID != f.placementID || report.Placements[0].Counts != want {
		t.Fatalf("days %+v, placements %+v", report.Days, report.Placements)
	}
	if other := must(events.PublisherEarnings(ctx, "pub_someone_else", models.SummaryFilter{From: today, To: today}))(t); len(other.Rows) != 0 {
		t.Fatalf("another publisher sees %+v", other.Rows)
	}
}

// mustPublisherShare books sharePaise to the publisher for the engagement of
// deliveryID the way verification does, under the engagement's payment key.
func (f fixture) mustPublisherShare(t *testing.T, deliveryID string, sharePaise int64) {
	t.Helper()
	ctx := context.Background()
	engagementID := "eng_" + strings.TrimPrefix(deliveryID, "dlv_")
	if _, err := f.pool.Exec(ctx, `
		WITH payable AS (
			INSERT INTO ledger_accounts (type, owner_ref) VALUES ('publisher_payable', $1)
			ON CONFLICT (type, owner_ref, currency) DO UPDATE SET type = EXCLUDED.type
			RETURNING id
		), source AS (
			INSERT INTO ledger_accounts (type, owner_ref, allow_negative) VALUES ('test_source', $2, true) RETURNING id
		), txn AS (
			INSERT INTO ledger_transactions (kind, idempotency_key, request_hash) VALUES ('test', 'engagement:' || $2, 'h') RETURNING id
		)
		INSERT INTO ledger_entries (transaction_id, account_id, amount)
		SELECT txn.id, payable.id, $3::bigint FROM txn, payable
		UNION ALL
		SELECT txn.id, source.id, -($3::bigint) FROM txn, source`, f.requester.PublisherID, engagementID, sharePaise); err != nil {
		t.Fatal(err)
	}
}
