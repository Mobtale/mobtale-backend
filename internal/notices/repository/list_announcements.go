package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/notices/models"
)

// A nil after starts at the newest.
const listAnnouncementsSQL = `
	SELECT id, audience, title, body, posted_by, created_at
	FROM announcements
	WHERE audience = ANY($1::text[])
	  AND ($2::timestamptz IS NULL OR (created_at, id) < ($2::timestamptz, $3::text))
	ORDER BY created_at DESC, id DESC
	LIMIT $4`

// Newest first.
func ListAnnouncements(ctx context.Context, q Querier, audiences []string, after *models.PageCursor, limit int) ([]models.Announcement, error) {
	var afterAt *time.Time
	var afterID string
	if after != nil {
		afterAt, afterID = &after.CreatedAt, after.ID
	}
	rows, err := q.Query(ctx, listAnnouncementsSQL, audiences, afterAt, afterID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []models.Announcement{}
	for rows.Next() {
		var a models.Announcement
		if err := rows.Scan(&a.ID, &a.Audience, &a.Title, &a.Body, &a.PostedBy, &a.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, a)
	}
	return items, rows.Err()
}
