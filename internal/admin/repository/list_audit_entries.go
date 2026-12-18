package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

// $1 = 0 starts from the newest entry; an empty $2 means every actor.
const listAuditEntriesSQL = `
	SELECT id, actor_id, method, route, target, request_id, status, created_at, finished_at
	FROM admin_audit_log
	WHERE ($1 = 0 OR id < $1) AND ($2 = '' OR actor_id = $2)
	ORDER BY id DESC
	LIMIT $3`

func ListAuditEntries(ctx context.Context, q Querier, before int64, actorID string, limit int) ([]models.AuditEntry, error) {
	rows, err := q.Query(ctx, listAuditEntriesSQL, before, actorID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	entries := []models.AuditEntry{}
	for rows.Next() {
		var e models.AuditEntry
		if err := rows.Scan(&e.ID, &e.ActorID, &e.Method, &e.Route, &e.Target, &e.RequestID, &e.Status, &e.CreatedAt, &e.FinishedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}
