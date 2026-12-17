package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

const insertEndpointSQL = `
	INSERT INTO webhook_endpoints (id, publisher_id, environment, url, created_at)
	VALUES ($1, $2, $3, $4, $5)`

// InsertEndpoint is ErrPublisherNotFound for an unknown publisher.
func InsertEndpoint(ctx context.Context, q Querier, e models.Endpoint) error {
	_, err := q.Exec(ctx, insertEndpointSQL, e.ID, e.PublisherID, e.Environment, e.URL, e.CreatedAt)
	if isForeignKeyViolation(err) {
		return models.ErrPublisherNotFound
	}
	return err
}
