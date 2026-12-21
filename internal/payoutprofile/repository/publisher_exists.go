package repository

import "context"

const publisherExistsSQL = `SELECT EXISTS (SELECT 1 FROM publishers WHERE id = $1)`

func PublisherExists(ctx context.Context, q Querier, publisherID string) (bool, error) {
	var exists bool
	err := q.QueryRow(ctx, publisherExistsSQL, publisherID).Scan(&exists)
	return exists, err
}
