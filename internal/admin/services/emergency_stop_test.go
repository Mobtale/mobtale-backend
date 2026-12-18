package services_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

func TestEmergencyStopStartsOnceAndClears(t *testing.T) {
	admin, _ := newTestAdmin(t)
	clearStops(t, admin)
	ctx := context.Background()

	if stopped, err := admin.DeliveryStopped(ctx); err != nil || stopped {
		t.Fatalf("stopped before any stop: %v, %v", stopped, err)
	}
	stop, started, err := admin.StartEmergencyStop(ctx, "dsh_a", "  bad creative live  ", time.Now())
	if err != nil || !started || stop.Reason != "bad creative live" || stop.StartedBy != "dsh_a" {
		t.Fatalf("start: %+v, %v, %v", stop, started, err)
	}
	again, started, err := admin.StartEmergencyStop(ctx, "dsh_b", "something else", time.Now())
	if err != nil || started || again.ID != stop.ID || again.Reason != stop.Reason {
		t.Fatalf("a second start must return the active stop: %+v, %v, %v", again, started, err)
	}
	if stopped, err := admin.DeliveryStopped(ctx); err != nil || !stopped {
		t.Fatalf("not stopped: %v, %v", stopped, err)
	}
	state, err := admin.EmergencyStopState(ctx)
	if err != nil || !state.Active || state.Latest.ID != stop.ID {
		t.Fatalf("state %+v, %v", state, err)
	}

	cleared, err := admin.ClearEmergencyStop(ctx, "dsh_b", time.Now())
	if err != nil || cleared.Active || cleared.Latest.ID != stop.ID || cleared.Latest.ClearedBy != "dsh_b" || cleared.Latest.ClearedAt == nil {
		t.Fatalf("clear: %+v, %v", cleared, err)
	}
	if stopped, err := admin.DeliveryStopped(ctx); err != nil || stopped {
		t.Fatalf("still stopped: %v, %v", stopped, err)
	}
	if again, err := admin.ClearEmergencyStop(ctx, "dsh_c", time.Now()); err != nil || again.Active || again.Latest.ClearedBy != "dsh_b" {
		t.Fatalf("clearing again must change nothing: %+v, %v", again, err)
	}
	if _, _, err := admin.StartEmergencyStop(ctx, "dsh_a", " ", time.Now()); !errors.Is(err, models.ErrInvalidReason) {
		t.Fatalf("empty reason: %v", err)
	}
}

func TestConcurrentEmergencyStopsLeaveOneActive(t *testing.T) {
	admin, pool := newTestAdmin(t)
	clearStops(t, admin)
	ctx := context.Background()
	const callers = 10
	ids := make([]string, callers)
	starts := make([]bool, callers)
	var wg sync.WaitGroup
	for i := range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			stop, started, err := admin.StartEmergencyStop(ctx, "dsh_race", "race", time.Now())
			if err != nil {
				t.Error(err)
			}
			ids[i], starts[i] = stop.ID, started
		}()
	}
	wg.Wait()
	startedCount := 0
	for i := range callers {
		if starts[i] {
			startedCount++
		}
		if ids[i] != ids[0] {
			t.Fatalf("callers saw different stops: %v", ids)
		}
	}
	var active int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM emergency_stops WHERE cleared_at IS NULL`).Scan(&active); err != nil {
		t.Fatal(err)
	}
	if startedCount != 1 || active != 1 {
		t.Fatalf("started %d, active %d; want 1 and 1", startedCount, active)
	}
}
