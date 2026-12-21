package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestIntegrationStatusesShowTheNewestSDKVersionAndRecentEvents(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	events := f.events(func(s *models.Settings) { s.IntegrationRecentWindow = time.Hour })

	must(events.IngestBatch(ctx, f.requester, []models.Event{event(1, models.EventSDKInitialized)}))(t)
	upgraded := f.mustRequester(t, "user-2")
	upgraded.SDKVersion = "1.5.0"
	must(events.IngestBatch(ctx, upgraded, []models.Event{event(1, models.EventSDKInitialized), event(2, models.EventGigImpression)}))(t)

	statuses := must(events.IntegrationStatuses(ctx, f.requester.PublisherID, time.Now()))(t)
	if len(statuses) != 1 {
		t.Fatalf("got %d statuses %+v, want 1", len(statuses), statuses)
	}
	got := statuses[0]
	if got.AppID != f.requester.AppID || got.AppName != "Shoply Android" || got.Environment != "live" || got.Platform != "android" ||
		got.SDKVersion != "1.5.0" || got.RecentEvents != 3 || time.Since(got.LastEventAt) > time.Minute {
		t.Fatalf("status %+v", got)
	}

	later := must(events.IntegrationStatuses(ctx, f.requester.PublisherID, time.Now().Add(2*time.Hour)))(t)
	if len(later) != 1 || later[0].RecentEvents != 0 || later[0].SDKVersion != "1.5.0" {
		t.Fatalf("two hours on: %+v", later)
	}
	if none := must(events.IntegrationStatuses(ctx, "pub_someone_else", time.Now()))(t); len(none) != 0 {
		t.Fatalf("another publisher sees %+v", none)
	}
}
