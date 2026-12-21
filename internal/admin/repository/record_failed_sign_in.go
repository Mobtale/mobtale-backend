package repository

import (
	"context"
	"time"
)

// The failure that reaches maxFailures locks the account until lockedUntil
// and starts the count again.
const recordFailedSignInSQL = `
	UPDATE dashboard_users SET
		failed_sign_ins = CASE WHEN failed_sign_ins + 1 >= $2 THEN 0 ELSE failed_sign_ins + 1 END,
		locked_until    = CASE WHEN failed_sign_ins + 1 >= $2 THEN $3 ELSE locked_until END
	WHERE id = $1`

func RecordFailedSignIn(ctx context.Context, q Querier, userID string, maxFailures int, lockedUntil time.Time) error {
	_, err := q.Exec(ctx, recordFailedSignInSQL, userID, maxFailures, lockedUntil)
	return err
}
