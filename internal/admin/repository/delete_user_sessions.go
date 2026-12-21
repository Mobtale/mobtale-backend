package repository

import "context"

// Every session of the user but keepTokenHash, which may be empty.
const deleteUserSessionsSQL = `DELETE FROM dashboard_sessions WHERE user_id = $1 AND token_hash <> $2`

func DeleteUserSessions(ctx context.Context, q Querier, userID, keepTokenHash string) error {
	_, err := q.Exec(ctx, deleteUserSessionsSQL, userID, keepTokenHash)
	return err
}
