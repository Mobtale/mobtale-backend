package services_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestIngestBatchStoresEachSequenceOnce(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	events := f.events(nil)
	progress := event(2, models.EventGigProgress)
	progress.Properties = map[string]any{"progressPct": 50.0}
	progress.EngagementID = "eng-1"
	batch := []models.Event{event(1, models.EventGigImpression), progress, event(1, models.EventGigOpened)}

	result, err := events.IngestBatch(ctx, f.requester, batch)
	if err != nil || result != (models.BatchResult{Accepted: 2, Duplicates: 1}) {
		t.Fatalf("first send: %+v, %v", result, err)
	}
	result, err = events.IngestBatch(ctx, f.requester, batch)
	if err != nil || result != (models.BatchResult{Accepted: 0, Duplicates: 3}) {
		t.Fatalf("resend: %+v, %v", result, err)
	}
	if n := f.countEvents(t, f.requester.SessionID); n != 2 {
		t.Fatalf("stored %d events, want 2", n)
	}

	var name, partnerUserID, environment, sdkVersion, platform, engagementID, properties string
	err = f.pool.QueryRow(ctx, `
		SELECT name, partner_user_id, environment, sdk_version, platform, sdk_engagement_id, properties::text
		FROM sdk_events WHERE session_id = $1 AND sequence = 2`, f.requester.SessionID).
		Scan(&name, &partnerUserID, &environment, &sdkVersion, &platform, &engagementID, &properties)
	if err != nil {
		t.Fatal(err)
	}
	if name != models.EventGigProgress || partnerUserID != f.requester.PartnerUserID || environment != "live" ||
		sdkVersion != "1.4.0" || platform != "android" || engagementID != "eng-1" || properties != `{"progressPct": 50}` {
		t.Fatalf("stored %s %s %s %s %s %s %s", name, partnerUserID, environment, sdkVersion, platform, engagementID, properties)
	}
	var first string
	if err := f.pool.QueryRow(ctx, `SELECT name FROM sdk_events WHERE session_id = $1 AND sequence = 1`, f.requester.SessionID).Scan(&first); err != nil || first != models.EventGigImpression {
		t.Fatalf("sequence 1 kept %q, %v; want the first one sent", first, err)
	}

	// Another session may reuse the same sequence numbers.
	other := f.mustRequester(t, "user-2")
	if result, err := events.IngestBatch(ctx, other, batch); err != nil || result.Accepted != 2 {
		t.Fatalf("other session: %+v, %v", result, err)
	}
}

func TestIngestBatchLinksOnlyDeliveriesIssuedToTheUser(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	events := f.events(nil)
	token := f.mustDeliveryToken(t, f.requester)
	other := f.mustRequester(t, "user-2")

	impression := event(1, models.EventGigImpression)
	impression.DeliveryToken = token
	garbage := event(2, models.EventGigOpened)
	garbage.DeliveryToken = "dlv_not-a-real-one.abc"
	if _, err := events.IngestBatch(ctx, f.requester, []models.Event{impression, garbage}); err != nil {
		t.Fatal(err)
	}
	if _, err := events.IngestBatch(ctx, other, []models.Event{impression}); err != nil {
		t.Fatal(err)
	}

	linked := func(r models.Requester, seq int64) bool {
		var has bool
		err := f.pool.QueryRow(ctx, `SELECT delivery_id IS NOT NULL FROM sdk_events WHERE session_id = $1 AND sequence = $2`, r.SessionID, seq).Scan(&has)
		if err != nil {
			t.Fatal(err)
		}
		return has
	}
	if !linked(f.requester, 1) {
		t.Error("the user's own delivery was not linked")
	}
	if linked(f.requester, 2) {
		t.Error("a made-up deliveryId was linked")
	}
	if linked(other, 1) {
		t.Error("another user's delivery was linked")
	}
}

func TestIngestBatchRefusesAnInvalidBatchWhole(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	events := f.events(func(s *models.Settings) { s.MaxBatchEvents = 2 })
	bad := event(2, "credits_granted")

	_, err := events.IngestBatch(ctx, f.requester, []models.Event{event(1, models.EventGigImpression), bad})
	var invalid models.InvalidEventError
	if !errors.As(err, &invalid) || invalid.Index != 1 {
		t.Fatalf("got %v, want event 1 refused", err)
	}
	if _, err := events.IngestBatch(ctx, f.requester, []models.Event{event(1, models.EventGigImpression), event(2, models.EventGigOpened), event(3, models.EventGigStarted)}); !errors.Is(err, models.ErrBatchTooLarge) {
		t.Fatalf("got %v, want ErrBatchTooLarge", err)
	}
	if n := f.countEvents(t, f.requester.SessionID); n != 0 {
		t.Fatalf("stored %d events from refused batches", n)
	}
}

func TestIngestBatchRateLimitsEachSession(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	events := f.events(func(s *models.Settings) { s.SessionLimit = 5 })

	if _, err := events.IngestBatch(ctx, f.requester, []models.Event{event(1, models.EventGigImpression), event(2, models.EventGigOpened), event(3, models.EventGigStarted)}); err != nil {
		t.Fatal(err)
	}
	_, err := events.IngestBatch(ctx, f.requester, []models.Event{event(4, models.EventGigProgress), event(5, models.EventGigProgress), event(6, models.EventGigCompleted)})
	var limited models.RateLimitedError
	if !errors.As(err, &limited) || limited.RetryAfter <= 0 || limited.RetryAfter > time.Minute {
		t.Fatalf("got %v, want RATE_LIMITED within a minute", err)
	}
	if n := f.countEvents(t, f.requester.SessionID); n != 3 {
		t.Fatalf("stored %d events, want only the first batch", n)
	}
	other := f.mustRequester(t, "user-2")
	if _, err := events.IngestBatch(ctx, other, []models.Event{event(1, models.EventGigImpression)}); err != nil {
		t.Fatalf("another session was limited too: %v", err)
	}
}

// Concurrent batches from one session take turns, so the limit holds.
func TestIngestBatchRateLimitHoldsUnderConcurrentBatches(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	events := f.events(func(s *models.Settings) { s.SessionLimit = 10 })

	const senders = 6
	var wg sync.WaitGroup
	errs := make([]error, senders)
	for i := range senders {
		wg.Add(1)
		go func() {
			defer wg.Done()
			base := int64(i * 3)
			_, errs[i] = events.IngestBatch(ctx, f.requester, []models.Event{
				event(base, models.EventGigProgress), event(base+1, models.EventGigProgress), event(base+2, models.EventGigProgress),
			})
		}()
	}
	wg.Wait()
	accepted, limited := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			accepted++
		case errors.Is(err, models.ErrRateLimited):
			limited++
		default:
			t.Fatal(err)
		}
	}
	if accepted != 3 || limited != 3 || f.countEvents(t, f.requester.SessionID) != 9 {
		t.Fatalf("accepted %d, limited %d, stored %d; want 3, 3 and 9", accepted, limited, f.countEvents(t, f.requester.SessionID))
	}
}
