package repository

import "context"

// Setting a password uses up any invite code and clears failed tries.
const setPasswordSQL = `
	UPDATE dashboard_users SET password_hash = $2, invite_code_hash = NULL, invite_expires_at = NULL, failed_sign_ins = 0, locked_until = NULL
	WHERE id = $1`

func SetPassword(ctx context.Context, q Querier, userID, passwordHash string) error {
	_, err := q.Exec(ctx, setPasswordSQL, userID, passwordHash)
	return err
}
