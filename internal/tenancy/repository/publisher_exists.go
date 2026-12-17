package repository

import "context"

const publisherExistsSQL = `SELECT EXISTS (SELECT 1 FROM publishers WHERE id = $1)`

func PublisherExists(ctx context.Context, q Querier, id string) (bool, error) {
	var exists bool
	err := q.QueryRow(ctx, publisherExistsSQL, id).Scan(&exists)
	return exists, err
}
