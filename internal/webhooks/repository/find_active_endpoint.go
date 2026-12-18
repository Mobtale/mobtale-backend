package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

const findActiveEndpointSQL = `
	SELECT id, publisher_id, environment, url, created_at FROM webhook_endpoints
	WHERE publisher_id = $1 AND environment = $2 AND retired_at IS NULL`

// FindActiveEndpoint returns false when the publisher has no endpoint for the environment.
func FindActiveEndpoint(ctx context.Context, q Querier, publisherID, environment string) (models.Endpoint, bool, error) {
	var e models.Endpoint
	err := q.QueryRow(ctx, findActiveEndpointSQL, publisherID, environment).Scan(&e.ID, &e.PublisherID, &e.Environment, &e.URL, &e.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Endpoint{}, false, nil
	}
	return e, err == nil, err
}
