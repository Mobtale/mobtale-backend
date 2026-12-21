package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

const findDashboardUserSQL = `SELECT ` + dashboardUserColumns + ` FROM dashboard_users WHERE id = $1 FOR UPDATE`

func FindDashboardUser(ctx context.Context, q Querier, id string) (models.DashboardUser, error) {
	u, err := scanDashboardUser(q.QueryRow(ctx, findDashboardUserSQL, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.DashboardUser{}, models.ErrUserNotFound
	}
	return u, err
}
