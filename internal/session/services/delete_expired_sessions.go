package services

import (
	"context"
	"fmt"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/session/repository"
)

// DeleteExpiredSessions removes sessions that expired more than keepFor ago,
// in batches so no single statement holds locks for long. Partner users are
// kept: their credits outlive any session.
func (s *Sessions) DeleteExpiredSessions(ctx context.Context, keepFor time.Duration, batch int) (int, error) {
	total := 0
	for {
		n, err := repository.DeleteExpiredSessions(ctx, s.pool, keepFor, batch)
		total += n
		if err != nil {
			return total, fmt.Errorf("delete expired sessions: %w", err)
		}
		if n < batch || ctx.Err() != nil {
			return total, ctx.Err()
		}
	}
}
