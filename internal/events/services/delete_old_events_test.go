package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestDeleteOldEventsKeepsRecentOnes(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	events := f.events(nil)
	batch := []models.Event{event(1, models.EventGigImpression), event(2, models.EventGigOpened), event(3, models.EventGigStarted)}
	if _, err := events.IngestBatch(ctx, f.requester, batch); err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(ctx, `UPDATE sdk_events SET received_at = now() - interval '100 days' WHERE session_id = $1 AND sequence < 3`, f.requester.SessionID); err != nil {
		t.Fatal(err)
	}

	deleted, err := events.DeleteOldEvents(ctx, 90*24*time.Hour, 1)
	if err != nil || deleted < 2 {
		t.Fatalf("deleted %d, %v; want at least this test's 2", deleted, err)
	}
	if n := f.countEvents(t, f.requester.SessionID); n != 1 {
		t.Fatalf("%d events left, want the recent one", n)
	}
}
