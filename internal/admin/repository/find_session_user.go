package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

const findSessionUserSQL = `
	SELECT ` + dashboardUserColumns + `
	FROM dashboard_users
	WHERE id = (SELECT user_id FROM dashboard_sessions WHERE token_hash = $1 AND expires_at > $2)
	  AND disabled_at IS NULL`

// An unknown or expired session, or a disabled user, is ErrInvalidToken.
func FindSessionUser(ctx context.Context, q Querier, tokenHash string, now time.Time) (models.DashboardUser, error) {
	u, err := scanDashboardUser(q.QueryRow(ctx, findSessionUserSQL, tokenHash, now))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.DashboardUser{}, models.ErrInvalidToken
	}
	return u, err
}
