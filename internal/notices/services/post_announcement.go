package services

import (
	"context"
	"fmt"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/notices/models"
	"github.com/Mobtale/mobtale-backend/internal/notices/repository"
	"github.com/Mobtale/mobtale-backend/internal/notices/rules"
)

func (n *Notices) PostAnnouncement(ctx context.Context, postedBy string, a models.NewAnnouncement, now time.Time) (models.Announcement, error) {
	cleaned, err := rules.CleanAnnouncement(a)
	if err != nil {
		return models.Announcement{}, err
	}
	posted := models.Announcement{
		ID:        rules.NewID(models.IDPrefixAnnouncement),
		Audience:  cleaned.Audience,
		Title:     cleaned.Title,
		Body:      cleaned.Body,
		PostedBy:  postedBy,
		CreatedAt: now.UTC().Truncate(time.Microsecond),
	}
	if err := repository.InsertAnnouncement(ctx, n.pool, posted); err != nil {
		return models.Announcement{}, fmt.Errorf("insert announcement: %w", err)
	}
	return posted, nil
}
