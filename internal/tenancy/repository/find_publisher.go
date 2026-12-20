package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

const findPublisherSQL = `SELECT id, name, created_at FROM publishers WHERE id = $1`

func FindPublisher(ctx context.Context, q Querier, id string) (models.Publisher, error) {
	var found models.Publisher
	err := q.QueryRow(ctx, findPublisherSQL, id).Scan(&found.ID, &found.Name, &found.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Publisher{}, models.ErrPublisherNotFound
	}
	return found, err
}
