package repository

import "context"

const deleteSessionSQL = `DELETE FROM dashboard_sessions WHERE token_hash = $1`

func DeleteSession(ctx context.Context, q Querier, tokenHash string) error {
	_, err := q.Exec(ctx, deleteSessionSQL, tokenHash)
	return err
}
