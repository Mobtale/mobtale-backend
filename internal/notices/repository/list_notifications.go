package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/notices/models"
)

// A nil after starts at the newest.
const listNotificationsSQL = `
	SELECT id, owner_kind, owner_id, kind, title, body, link, created_at
	FROM notifications
	WHERE owner_kind = $1 AND owner_id = $2
	  AND ($3::timestamptz IS NULL OR (created_at, id) < ($3::timestamptz, $4::text))
	ORDER BY created_at DESC, id DESC
	LIMIT $5`

// Newest first.
func ListNotifications(ctx context.Context, q Querier, owner models.Owner, after *models.PageCursor, limit int) ([]models.Notification, error) {
	var afterAt *time.Time
	var afterID string
	if after != nil {
		afterAt, afterID = &after.CreatedAt, after.ID
	}
	rows, err := q.Query(ctx, listNotificationsSQL, owner.Kind, owner.ID, afterAt, afterID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []models.Notification{}
	for rows.Next() {
		var n models.Notification
		if err := rows.Scan(&n.ID, &n.Owner.Kind, &n.Owner.ID, &n.Kind, &n.Title, &n.Body, &n.Link, &n.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, n)
	}
	return items, rows.Err()
}
