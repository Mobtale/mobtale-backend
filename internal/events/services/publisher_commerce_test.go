package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestPublisherCommerceAddsUpConfirmedOrders(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	events := f.events(nil)
	for _, r := range []struct {
		order, status string
		paise         int64
		total         *int64
	}{
		{"with-total", "confirmed", 500, ptr(int64(10000))},
		{"bigger", "confirmed", 300, ptr(int64(20001))},
		{"no-total", "confirmed", 700, nil},
		{"cancelled", "cancelled", 900, ptr(int64(50000))},
	} {
		if _, err := f.pool.Exec(ctx, `
			INSERT INTO redemptions (id, publisher_id, environment, partner_user_id, order_ref, amount_credits, amount_paise, order_total_paise, status, created_at, expires_at, decided_at)
			VALUES ($1, $2, 'live', $3, $4, 1, $5, $6, $7, now(), now() + interval '1 hour', now())`,
			"rdm_commerce_"+r.order+"_"+f.requester.PartnerUserID, f.requester.PublisherID, f.requester.PartnerUserID, r.order, r.paise, r.total, r.status); err != nil {
			t.Fatal(err)
		}
	}
	today := utcDate(time.Now())
	report := must(events.PublisherCommerce(ctx, f.requester.PublisherID, models.SummaryFilter{From: today, To: today}))(t)
	want := models.CommerceCounts{Confirmed: 3, OrdersWithTotal: 2, OrderTotalPaise: 30001, RedeemedPaise: 1500, RedeemedOnTotalledPaise: 800}
	if report.Totals != want || len(report.Days) != 1 || report.Days[0].Counts != want || !report.Days[0].Day.Equal(today) {
		t.Fatalf("report %+v, want totals %+v", report, want)
	}
	sandbox := must(events.PublisherCommerce(ctx, f.requester.PublisherID, models.SummaryFilter{From: today, To: today, Environment: "sandbox"}))(t)
	if sandbox.Totals != (models.CommerceCounts{}) {
		t.Fatalf("sandbox %+v", sandbox.Totals)
	}
	other := must(events.PublisherCommerce(ctx, "pub_someone_else", models.SummaryFilter{From: today, To: today}))(t)
	if other.Totals != (models.CommerceCounts{}) || len(other.Days) != 0 {
		t.Fatalf("another publisher sees %+v", other)
	}
	listed := must(events.PublisherRedemptions(ctx, models.TransactionFilter{PublisherID: f.requester.PublisherID, Status: "confirmed"}))(t)
	totals := map[string]*int64{}
	for _, item := range listed.Items {
		totals[item.OrderRef] = item.OrderTotalPaise
	}
	if totals["with-total"] == nil || *totals["with-total"] != 10000 || totals["no-total"] != nil {
		t.Fatalf("listed totals %+v", listed.Items)
	}
	if _, err := events.PublisherCommerce(ctx, f.requester.PublisherID, models.SummaryFilter{From: today, To: today.AddDate(0, 0, -1)}); err == nil {
		t.Fatal("a backwards range was accepted")
	}
}

func ptr[T any](v T) *T { return &v }
