package repository

import "context"

const appExistsSQL = `SELECT EXISTS (SELECT 1 FROM apps WHERE id = $1)`

func AppExists(ctx context.Context, q Querier, id string) (bool, error) {
	var exists bool
	err := q.QueryRow(ctx, appExistsSQL, id).Scan(&exists)
	return exists, err
}
