package jobs

import (
	"context"
	"log/slog"
	"time"

	eventservices "github.com/Mobtale/mobtale-backend/internal/events/services"
)

func rollUpEventsOnce(ctx context.Context, log *slog.Logger, events *eventservices.Events, lookback time.Duration) {
	rows, err := events.RollUpEvents(ctx, time.Now(), lookback)
	if err != nil {
		log.Error("event rollup failed", "error", err)
		return
	}
	log.Info("event rollup done", "rows", rows)
}
