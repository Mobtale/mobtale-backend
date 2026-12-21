package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/notices/models"
)

const insertNotificationSQL = `
	INSERT INTO notifications (id, owner_kind, owner_id, kind, title, body, link, dedupe_key, created_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	ON CONFLICT (dedupe_key) DO NOTHING`

func InsertNotification(ctx context.Context, q Querier, n models.Notification, dedupeKey string) error {
	_, err := q.Exec(ctx, insertNotificationSQL, n.ID, n.Owner.Kind, n.Owner.ID, n.Kind, n.Title, n.Body, n.Link, dedupeKey, n.CreatedAt)
	return err
}
