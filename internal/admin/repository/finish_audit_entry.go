package repository

import (
	"context"
	"time"
)

const finishAuditEntrySQL = `
	UPDATE admin_audit_log SET status = $2, finished_at = $3
	WHERE id = $1 AND status IS NULL`

func FinishAuditEntry(ctx context.Context, q Querier, id int64, status int, at time.Time) error {
	_, err := q.Exec(ctx, finishAuditEntrySQL, id, status, at)
	return err
}
