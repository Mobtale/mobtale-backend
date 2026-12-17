package services

import (
	"context"
	"fmt"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/repository"
)

// DeleteOldDecisions removes decisions made more than keepFor ago, in batches
// so no single statement holds locks for long. Decisions that created a
// delivery are kept with it.
func (s *Decisioning) DeleteOldDecisions(ctx context.Context, keepFor time.Duration, batch int) (int, error) {
	total := 0
	for {
		n, err := repository.DeleteOldDecisions(ctx, s.pool, keepFor, batch)
		total += n
		if err != nil {
			return total, fmt.Errorf("delete old decisions: %w", err)
		}
		if n < batch || ctx.Err() != nil {
			return total, ctx.Err()
		}
	}
}
