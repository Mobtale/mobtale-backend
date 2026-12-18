package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

const insertAuditEntrySQL = `
	INSERT INTO admin_audit_log (actor_id, method, route, target, request_id, created_at)
	VALUES ($1, $2, $3, $4, $5, $6)
	RETURNING id`

func InsertAuditEntry(ctx context.Context, q Querier, e models.AuditEntry) (int64, error) {
	var id int64
	err := q.QueryRow(ctx, insertAuditEntrySQL, e.ActorID, e.Method, e.Route, e.Target, e.RequestID, e.CreatedAt).Scan(&id)
	return id, err
}
