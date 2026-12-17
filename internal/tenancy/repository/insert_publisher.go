package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

const insertPublisherSQL = `
	INSERT INTO publishers (id, name)
	VALUES ($1, $2)
	RETURNING created_at`

func InsertPublisher(ctx context.Context, q Querier, publisher models.Publisher) (models.Publisher, error) {
	err := q.QueryRow(ctx, insertPublisherSQL, publisher.ID, publisher.Name).Scan(&publisher.CreatedAt)
	return publisher, err
}
