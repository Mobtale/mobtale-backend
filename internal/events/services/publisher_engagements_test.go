package services_test

import (
	"context"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestPublisherEngagementsPageNewestFirstWithStatusAndShare(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	events := f.events(nil)

	verified := deliveryOf(f.mustDeliveryToken(t, f.requester))
	f.mustEngagement(t, verified, "verified")
	f.mustPublisherShare(t, verified, 300)
	reversed := f.mustDelivery(t, f.mustRequester(t, "user-2"))
	f.mustEngagement(t, reversed, "reversed")
	rejected := f.mustDelivery(t, f.mustRequester(t, "user-3"))
	f.mustEngagement(t, rejected, "rejected")

	all := must(events.PublisherEngagements(ctx, models.TransactionFilter{PublisherID: f.requester.PublisherID}))(t)
	if len(all.Items) != 3 {
		t.Fatalf("items %+v", all.Items)
	}
	byStatus := map[string]models.PublisherEngagement{}
	for _, e := range all.Items {
		byStatus[e.Status] = e
	}
	if e := byStatus["verified"]; e.EarnedPaise != 300 || e.CampaignName != "Mango Fizz launch" || e.BrandName != "Mango Fizz" || e.PlacementName != "Earn tab" || e.CompletedAt == nil {
		t.Errorf("verified %+v", e)
	}
	if e := byStatus["reversed"]; e.ReversedAt == nil || e.ReversalReason != "mistake" {
		t.Errorf("reversed %+v", e)
	}
	if _, ok := byStatus["rejected"]; !ok {
		t.Errorf("no rejected engagement in %+v", all.Items)
	}

	for _, status := range []string{"verified", "reversed", "rejected"} {
		page := must(events.PublisherEngagements(ctx, models.TransactionFilter{PublisherID: f.requester.PublisherID, Status: status}))(t)
		if len(page.Items) != 1 || page.Items[0].Status != status {
			t.Errorf("status %s: %+v", status, page.Items)
		}
	}
	first := must(events.PublisherEngagements(ctx, models.TransactionFilter{PublisherID: f.requester.PublisherID, Limit: 2}))(t)
	second := must(events.PublisherEngagements(ctx, models.TransactionFilter{PublisherID: f.requester.PublisherID, Limit: 2, Cursor: first.NextCursor}))(t)
	if len(first.Items) != 2 || first.NextCursor == "" || len(second.Items) != 1 || second.NextCursor != "" || second.Items[0].ID == first.Items[1].ID {
		t.Fatalf("pages %+v then %+v", first, second)
	}
	if _, err := events.PublisherEngagements(ctx, models.TransactionFilter{PublisherID: f.requester.PublisherID, Status: "pending"}); err != models.ErrInvalidTransactionFilter {
		t.Fatalf("unknown status: %v", err)
	}
	if none := must(events.PublisherEngagements(ctx, models.TransactionFilter{PublisherID: "pub_someone_else"}))(t); len(none.Items) != 0 {
		t.Fatalf("another publisher sees %+v", none.Items)
	}
}
