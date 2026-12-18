package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

const insertDashboardUserSQL = `
	INSERT INTO dashboard_users (id, name, role, brand_id, publisher_id, token_hash, token_prefix, created_at)
	VALUES ($1, $2, $3, nullif($4, ''), nullif($5, ''), $6, $7, $8)`

// An unknown brand is ErrBrandNotFound and an unknown publisher ErrPublisherNotFound.
func InsertDashboardUser(ctx context.Context, q Querier, u models.DashboardUser, tokenHash string) error {
	_, err := q.Exec(ctx, insertDashboardUserSQL, u.ID, u.Name, u.Role, u.BrandID, u.PublisherID, tokenHash, u.TokenPrefix, u.CreatedAt)
	switch {
	case isForeignKeyViolationOn(err, "dashboard_users_brand_fkey"):
		return models.ErrBrandNotFound
	case isForeignKeyViolationOn(err, "dashboard_users_publisher_fkey"):
		return models.ErrPublisherNotFound
	}
	return err
}
