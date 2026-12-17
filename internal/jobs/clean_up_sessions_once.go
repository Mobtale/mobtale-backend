package jobs

import (
	"context"
	"log/slog"
	"time"

	sessionservices "github.com/Mobtale/mobtale-backend/internal/session/services"
)

func cleanUpSessionsOnce(ctx context.Context, log *slog.Logger, sessions *sessionservices.Sessions, retention time.Duration, batch int) {
	deleted, err := sessions.DeleteExpiredSessions(ctx, retention, batch)
	if err != nil {
		log.Error("session cleanup failed", "error", err, "deleted", deleted)
		return
	}
	log.Info("session cleanup done", "deleted", deleted)
}
