package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/notices/models"
	"github.com/Mobtale/mobtale-backend/internal/notices/repository"
	"github.com/Mobtale/mobtale-backend/internal/notices/rules"
)

// Announcements is one newest-first page of the announcements for the viewer's audience.
func (n *Notices) Announcements(ctx context.Context, viewer models.Viewer, req models.PageRequest) (models.AnnouncementPage, error) {
	after, err := rules.DecodeCursor(req.Cursor)
	if err != nil {
		return models.AnnouncementPage{}, err
	}
	size := rules.PageSize(req.Limit, n.settings.PageSizeDefault, n.settings.PageSizeMax)
	items, err := repository.ListAnnouncements(ctx, n.pool, rules.AudiencesFor(viewer.Audience), after, size+1)
	if err != nil {
		return models.AnnouncementPage{}, fmt.Errorf("list announcements: %w", err)
	}
	page := models.AnnouncementPage{Items: items}
	if len(items) > size {
		page.Items = items[:size]
		last := page.Items[size-1]
		page.NextCursor = rules.EncodeCursor(models.PageCursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	return page, nil
}
