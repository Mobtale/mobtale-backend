package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
)

// DisableDashboardUser turns the user's token off at once. Disabling an
// already disabled user changes nothing.
func (a *Admin) DisableDashboardUser(ctx context.Context, id string, now time.Time) (models.DashboardUser, error) {
	u, err := repository.DisableDashboardUser(ctx, a.pool, id, now.UTC().Truncate(time.Microsecond))
	if errors.Is(err, models.ErrUserNotFound) {
		return models.DashboardUser{}, err
	}
	if err != nil {
		return models.DashboardUser{}, fmt.Errorf("disable dashboard user: %w", err)
	}
	return u, nil
}
