package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

// Disabling twice keeps the first time.
const disableDashboardUserSQL = `
	UPDATE dashboard_users SET disabled_at = coalesce(disabled_at, $2)
	WHERE id = $1
	RETURNING ` + dashboardUserColumns

func DisableDashboardUser(ctx context.Context, q Querier, id string, at time.Time) (models.DashboardUser, error) {
	u, err := scanDashboardUser(q.QueryRow(ctx, disableDashboardUserSQL, id, at))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.DashboardUser{}, models.ErrUserNotFound
	}
	return u, err
}
