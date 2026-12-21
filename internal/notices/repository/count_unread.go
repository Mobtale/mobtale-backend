package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/notices/models"
)

const countUnreadSQL = `
	SELECT count(*)
	FROM notifications
	WHERE owner_kind = $1 AND owner_id = $2
	  AND created_at > coalesce((SELECT seen_through FROM notifications_seen WHERE user_id = $3), '-infinity')`

func CountUnread(ctx context.Context, q Querier, owner models.Owner, userID string) (int, error) {
	var count int
	err := q.QueryRow(ctx, countUnreadSQL, owner.Kind, owner.ID, userID).Scan(&count)
	return count, err
}
