package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/session/repository"
)

// DeleteOldDailyUsers removes daily active user rows older than
// DailyUsersRetention, in batches. With no retention set it keeps them all.
func (s *Sessions) DeleteOldDailyUsers(ctx context.Context, batch int) (int, error) {
	if s.settings.DailyUsersRetention <= 0 {
		return 0, nil
	}
	total := 0
	for {
		n, err := repository.DeleteOldDailyUsers(ctx, s.pool, s.settings.DailyUsersRetention, batch)
		total += n
		if err != nil {
			return total, fmt.Errorf("delete old daily users: %w", err)
		}
		if n < batch || ctx.Err() != nil {
			return total, ctx.Err()
		}
	}
}
