package jobs

import (
	"context"
	"log/slog"
	"time"

	eventservices "github.com/Mobtale/mobtale-backend/internal/events/services"
)

// RunEventRollup rebuilds the daily event summaries of the days lookback
// reaches, once at start and then every interval.
func RunEventRollup(ctx context.Context, log *slog.Logger, events *eventservices.Events, interval, lookback time.Duration) {
	rollUpEventsOnce(ctx, log, events, lookback)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			rollUpEventsOnce(ctx, log, events, lookback)
		}
	}
}
