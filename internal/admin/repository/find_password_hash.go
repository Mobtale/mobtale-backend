package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

const findPasswordHashSQL = `SELECT coalesce(password_hash, '') FROM dashboard_users WHERE id = $1 AND disabled_at IS NULL FOR UPDATE`

func FindPasswordHash(ctx context.Context, q Querier, userID string) (string, error) {
	var hash string
	err := q.QueryRow(ctx, findPasswordHashSQL, userID).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", models.ErrUserNotFound
	}
	return hash, err
}
