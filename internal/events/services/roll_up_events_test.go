package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestRollUpEventsCountsEachDayAndRebuildsIt(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	events := f.events(nil)
	other := f.mustRequester(t, "user-2")
	token := f.mustDeliveryToken(t, f.requester)

	viewed := event(1, "gig_impression")
	viewed.DeliveryToken = token
	must(events.IngestBatch(ctx, f.requester, []models.Event{event(0, "sdk_initialized"), viewed}))(t)
	must(events.IngestBatch(ctx, other, []models.Event{event(0, "sdk_initialized")}))(t)
	campaignID := f.campaignOfEvents(t, f.requester.SessionID)

	now := time.Now()
	must(events.RollUpEvents(ctx, now, time.Hour))(t)
	today := utcDate(now)
	filter := models.SummaryFilter{From: today, To: today, AppID: f.requester.AppID}
	got := must(events.DailySummaries(ctx, filter))(t)
	want := []models.DailySummary{
		{Day: today, PublisherID: f.requester.PublisherID, AppID: f.requester.AppID, AppName: "Shoply Android", Environment: "live", Name: "sdk_initialized", Events: 2, Users: 2, Sessions: 2},
		{Day: today, PublisherID: f.requester.PublisherID, AppID: f.requester.AppID, AppName: "Shoply Android", Environment: "live", CampaignID: campaignID, CampaignName: "Mango Fizz launch", Name: "gig_impression", Events: 1, Users: 1, Sessions: 1},
	}
	assertSummaries(t, got, want)

	// Running again changes nothing, and a later batch is counted on the next run.
	must(events.RollUpEvents(ctx, now, time.Hour))(t)
	assertSummaries(t, must(events.DailySummaries(ctx, filter))(t), want)
	must(events.IngestBatch(ctx, f.requester, []models.Event{event(2, "sdk_initialized")}))(t)
	must(events.RollUpEvents(ctx, time.Now(), time.Hour))(t)
	want[0].Events = 3
	assertSummaries(t, must(events.DailySummaries(ctx, filter))(t), want)

	byCampaign := filter
	byCampaign.CampaignID = campaignID
	assertSummaries(t, must(events.DailySummaries(ctx, byCampaign))(t), want[1:])
}

func TestRollUpEventsUsesTheBusinessDayAndLeavesOlderDays(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	kolkata, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}
	events := f.events(func(s *models.Settings) { s.DayLocation = kolkata })
	must(events.IngestBatch(ctx, f.requester, []models.Event{event(0, "sdk_initialized"), event(1, "gig_impression"), event(2, "gig_abandoned")}))(t)

	// Half past midnight in Kolkata on 17 December 2030: one event came in
	// late on the 16th, one early on the 17th, and one a week before.
	now := time.Date(2030, 12, 16, 19, 0, 0, 0, time.UTC)
	f.setReceivedAt(t, f.requester.SessionID, 0, time.Date(2030, 12, 16, 18, 0, 0, 0, time.UTC))
	f.setReceivedAt(t, f.requester.SessionID, 1, time.Date(2030, 12, 16, 18, 45, 0, 0, time.UTC))
	f.setReceivedAt(t, f.requester.SessionID, 2, time.Date(2030, 12, 9, 18, 45, 0, 0, time.UTC))

	// The week-old day was summed earlier; a run that does not reach it must leave it.
	must(events.RollUpEvents(ctx, time.Date(2030, 12, 10, 12, 0, 0, 0, time.UTC), time.Hour))(t)
	must(events.RollUpEvents(ctx, now, time.Hour))(t)

	got := must(events.DailySummaries(ctx, models.SummaryFilter{
		From: time.Date(2030, 12, 1, 0, 0, 0, 0, time.UTC), To: time.Date(2030, 12, 31, 0, 0, 0, 0, time.UTC), AppID: f.requester.AppID,
	}))(t)
	row := func(day int, name string) models.DailySummary {
		return models.DailySummary{
			Day: time.Date(2030, 12, day, 0, 0, 0, 0, time.UTC), PublisherID: f.requester.PublisherID, AppID: f.requester.AppID,
			AppName: "Shoply Android", Environment: "live", Name: name, Events: 1, Users: 1, Sessions: 1,
		}
	}
	assertSummaries(t, got, []models.DailySummary{row(10, "gig_abandoned"), row(16, "sdk_initialized"), row(17, "gig_impression")})
}

func TestDailySummariesChecksTheFilter(t *testing.T) {
	f := newFixture(t)
	events := f.events(func(s *models.Settings) { s.MaxSummaryDays = 7 })
	_, err := events.DailySummaries(context.Background(), models.SummaryFilter{
		From: time.Date(2030, 12, 1, 0, 0, 0, 0, time.UTC), To: time.Date(2030, 12, 8, 0, 0, 0, 0, time.UTC),
	})
	if err != models.ErrSummaryRangeTooLong {
		t.Fatalf("got %v, want %v", err, models.ErrSummaryRangeTooLong)
	}
}

func utcDate(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func assertSummaries(t *testing.T, got, want []models.DailySummary) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d summaries %+v, want %d %+v", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("summary %d:\n got %+v\nwant %+v", i, got[i], want[i])
		}
	}
}

func (f fixture) campaignOfEvents(t *testing.T, sessionID string) string {
	t.Helper()
	var id string
	err := f.pool.QueryRow(context.Background(), `
		SELECT d.campaign_id FROM sdk_events e JOIN deliveries d ON d.id = e.delivery_id WHERE e.session_id = $1`, sessionID).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (f fixture) setReceivedAt(t *testing.T, sessionID string, seq int64, at time.Time) {
	t.Helper()
	if _, err := f.pool.Exec(context.Background(), `UPDATE sdk_events SET received_at = $3 WHERE session_id = $1 AND sequence = $2`, sessionID, seq, at); err != nil {
		t.Fatal(err)
	}
}
