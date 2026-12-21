package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/notices/models"
)

const insertAnnouncementSQL = `
	INSERT INTO announcements (id, audience, title, body, posted_by, created_at)
	VALUES ($1, $2, $3, $4, $5, $6)`

func InsertAnnouncement(ctx context.Context, q Querier, a models.Announcement) error {
	_, err := q.Exec(ctx, insertAnnouncementSQL, a.ID, a.Audience, a.Title, a.Body, a.PostedBy, a.CreatedAt)
	return err
}
