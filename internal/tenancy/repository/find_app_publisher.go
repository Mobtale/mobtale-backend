package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

const findAppPublisherSQL = `SELECT publisher_id FROM apps WHERE id = $1`

func FindAppPublisher(ctx context.Context, q Querier, appID string) (string, error) {
	var publisherID string
	err := q.QueryRow(ctx, findAppPublisherSQL, appID).Scan(&publisherID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", models.ErrAppNotFound
	}
	return publisherID, err
}
