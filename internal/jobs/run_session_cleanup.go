package jobs

import (
	"context"
	"log/slog"
	"time"

	sessionservices "github.com/Mobtale/mobtale-backend/internal/session/services"
)

// RunSessionCleanup deletes sessions that expired more than retention ago,
// batch rows at a time, once at start and then every interval.
func RunSessionCleanup(ctx context.Context, log *slog.Logger, sessions *sessionservices.Sessions, interval, retention time.Duration, batch int) {
	cleanUpSessionsOnce(ctx, log, sessions, retention, batch)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cleanUpSessionsOnce(ctx, log, sessions, retention, batch)
		}
	}
}
