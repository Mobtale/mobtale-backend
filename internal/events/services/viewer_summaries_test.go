package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestViewerSummariesShowEachViewerOnlyItsOwnRows(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	events := f.events(nil)
	viewed := event(1, "gig_impression")
	viewed.DeliveryToken = f.mustDeliveryToken(t, f.requester)
	must(events.IngestBatch(ctx, f.requester, []models.Event{event(0, "sdk_initialized"), viewed}))(t)
	campaignID := f.campaignOfEvents(t, f.requester.SessionID)
	now := time.Now()
	must(events.RollUpEvents(ctx, now, time.Hour))(t)

	today := utcDate(now)
	ownApp := models.SummaryFilter{From: today, To: today, AppID: f.requester.AppID}
	initialized := models.DailySummary{Day: today, PublisherID: f.requester.PublisherID, AppID: f.requester.AppID, AppName: "Shoply Android", Environment: "live", Name: "sdk_initialized", Events: 1, Users: 1, Sessions: 1}
	impression := initialized
	impression.CampaignID, impression.CampaignName, impression.Name = campaignID, "Mango Fizz launch", "gig_impression"

	view := func(v models.Viewer, filter models.SummaryFilter) []models.DailySummary {
		t.Helper()
		_, got, err := events.ViewerSummaries(ctx, v, filter)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	assertSummaries(t, view(models.Viewer{}, ownApp), []models.DailySummary{initialized, impression})
	// The brand sees its campaign's row only, not the app's other events.
	assertSummaries(t, view(models.Viewer{BrandID: f.brandID}, ownApp), []models.DailySummary{impression})
	assertSummaries(t, view(models.Viewer{PublisherID: f.requester.PublisherID}, ownApp), []models.DailySummary{initialized, impression})

	// Asking for someone else's rows by name finds nothing.
	otherBrand := ownApp
	otherBrand.BrandID = f.brandID
	assertSummaries(t, view(models.Viewer{BrandID: "brd_someone_else"}, otherBrand), nil)
	otherPublisher := ownApp
	otherPublisher.PublisherID = f.requester.PublisherID
	assertSummaries(t, view(models.Viewer{PublisherID: "pub_someone_else"}, otherPublisher), nil)
}
