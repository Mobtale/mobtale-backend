package services

import (
	"context"
	"fmt"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/repository"
)

// DeleteOldEvents removes events received more than keepFor ago, in batches
// so no single statement holds locks for long.
func (s *Events) DeleteOldEvents(ctx context.Context, keepFor time.Duration, batch int) (int, error) {
	total := 0
	for {
		n, err := repository.DeleteOldEvents(ctx, s.pool, keepFor, batch)
		total += n
		if err != nil {
			return total, fmt.Errorf("delete old events: %w", err)
		}
		if n < batch || ctx.Err() != nil {
			return total, ctx.Err()
		}
	}
}
