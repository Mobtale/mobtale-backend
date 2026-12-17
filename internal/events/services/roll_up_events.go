package services

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/events/repository"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

// RollUpEvents rebuilds the daily summaries of every day from the one holding
// now-lookback to today, so late batches and resends are always counted.
// Rebuilding a whole day makes the job safe to run again and again. It
// returns how many summary rows it wrote.
func (s *Events) RollUpEvents(ctx context.Context, now time.Time, lookback time.Duration) (int, error) {
	days := rules.RecentDays(now, lookback, s.settings.DayLocation)
	var written int
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := repository.LockRollup(ctx, tx); err != nil {
			return fmt.Errorf("lock rollup: %w", err)
		}
		if err := repository.DeleteRollups(ctx, tx, days); err != nil {
			return fmt.Errorf("delete rollups: %w", err)
		}
		n, err := repository.InsertRollups(ctx, tx, days, s.settings.DayLocation.String())
		if err != nil {
			return fmt.Errorf("insert rollups: %w", err)
		}
		written = n
		return nil
	})
	return written, err
}
