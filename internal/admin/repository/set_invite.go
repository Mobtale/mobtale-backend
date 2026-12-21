package repository

import (
	"context"
	"time"
)

// A new invite code replaces the old one, which stops working.
const setInviteSQL = `UPDATE dashboard_users SET invite_code_hash = $2, invite_expires_at = $3, failed_sign_ins = 0, locked_until = NULL WHERE id = $1`

func SetInvite(ctx context.Context, q Querier, id, codeHash string, expiresAt time.Time) error {
	_, err := q.Exec(ctx, setInviteSQL, id, codeHash, expiresAt)
	return err
}
