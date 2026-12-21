package services_test

import (
	"context"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestPublisherRedemptionsListTheirOwnNewestFirst(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	events := f.events(nil)
	for i, status := range []string{"confirmed", "cancelled"} {
		decided := "now()"
		if _, err := f.pool.Exec(ctx, `
			INSERT INTO redemptions (id, publisher_id, environment, partner_user_id, order_ref, amount_credits, amount_paise, status, created_at, expires_at, decided_at)
			VALUES ($1, $2, 'live', $3, $4, 5, 500, $5, now() + make_interval(secs => $6), now() + interval '1 hour', `+decided+`)`,
			"rdm_test_"+status+"_"+f.requester.PartnerUserID, f.requester.PublisherID, f.requester.PartnerUserID, "order-"+status, status, i); err != nil {
			t.Fatal(err)
		}
	}
	page := must(events.PublisherRedemptions(ctx, models.TransactionFilter{PublisherID: f.requester.PublisherID}))(t)
	if len(page.Items) != 2 || page.Items[0].OrderRef != "order-cancelled" || page.Items[1].OrderRef != "order-confirmed" ||
		page.Items[1].AmountCredits != 5 || page.Items[1].AmountPaise != 500 || page.Items[1].DecidedAt == nil {
		t.Fatalf("items %+v", page.Items)
	}
	confirmed := must(events.PublisherRedemptions(ctx, models.TransactionFilter{PublisherID: f.requester.PublisherID, Status: "confirmed"}))(t)
	if len(confirmed.Items) != 1 || confirmed.Items[0].Status != "confirmed" {
		t.Fatalf("confirmed %+v", confirmed.Items)
	}
	if none := must(events.PublisherRedemptions(ctx, models.TransactionFilter{PublisherID: "pub_someone_else"}))(t); len(none.Items) != 0 {
		t.Fatalf("another publisher sees %+v", none.Items)
	}
}
