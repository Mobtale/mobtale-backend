package repository

import "context"

const clearFailedSignInsSQL = `UPDATE dashboard_users SET failed_sign_ins = 0, locked_until = NULL WHERE id = $1`

func ClearFailedSignIns(ctx context.Context, q Querier, userID string) error {
	_, err := q.Exec(ctx, clearFailedSignInsSQL, userID)
	return err
}
