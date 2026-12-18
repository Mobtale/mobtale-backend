package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

const findActiveUserByTokenHashSQL = `SELECT ` + dashboardUserColumns + ` FROM dashboard_users WHERE token_hash = $1 AND disabled_at IS NULL`

// A disabled user reads as ErrInvalidToken, like an unknown one.
func FindActiveUserByTokenHash(ctx context.Context, q Querier, tokenHash string) (models.DashboardUser, error) {
	u, err := scanDashboardUser(q.QueryRow(ctx, findActiveUserByTokenHashSQL, tokenHash))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.DashboardUser{}, models.ErrInvalidToken
	}
	return u, err
}
