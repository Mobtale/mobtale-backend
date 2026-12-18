package repository

import (
	"context"
	"time"
)

const retireEndpointSQL = `
	UPDATE webhook_endpoints SET retired_at = $3
	WHERE publisher_id = $1 AND environment = $2 AND retired_at IS NULL`

// RetireEndpoint retires a publisher's active endpoint for an environment, if any.
func RetireEndpoint(ctx context.Context, q Querier, publisherID, environment string, at time.Time) error {
	_, err := q.Exec(ctx, retireEndpointSQL, publisherID, environment, at)
	return err
}
