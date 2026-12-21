package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
)

// DisableDashboardUser turns the user's token and sessions off at once. Disabling an
// already disabled user changes nothing.
func (a *Admin) DisableDashboardUser(ctx context.Context, id string, now time.Time) (models.DashboardUser, error) {
	var u models.DashboardUser
	err := pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		var err error
		u, err = repository.DisableDashboardUser(ctx, tx, id, now.UTC().Truncate(time.Microsecond))
		if errors.Is(err, models.ErrUserNotFound) {
			return err
		}
		if err != nil {
			return fmt.Errorf("disable dashboard user: %w", err)
		}
		return repository.DeleteUserSessions(ctx, tx, id, "")
	})
	return u, err
}
