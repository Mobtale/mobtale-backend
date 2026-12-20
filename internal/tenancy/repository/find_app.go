package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

const findAppSQL = `SELECT id, publisher_id, name, platform, created_at FROM apps WHERE id = $1`

func FindApp(ctx context.Context, q Querier, id string) (models.App, error) {
	var a models.App
	err := q.QueryRow(ctx, findAppSQL, id).Scan(&a.ID, &a.PublisherID, &a.Name, &a.Platform, &a.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.App{}, models.ErrAppNotFound
	}
	return a, err
}
