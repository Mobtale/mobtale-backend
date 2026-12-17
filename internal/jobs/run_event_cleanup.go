package jobs

import (
	"context"
	"log/slog"
	"time"

	eventservices "github.com/Mobtale/mobtale-backend/internal/events/services"
)

// RunEventCleanup deletes SDK events received more than retention ago, batch
// rows at a time, once at start and then every interval.
func RunEventCleanup(ctx context.Context, log *slog.Logger, events *eventservices.Events, interval, retention time.Duration, batch int) {
	cleanUpEventsOnce(ctx, log, events, retention, batch)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cleanUpEventsOnce(ctx, log, events, retention, batch)
		}
	}
}
