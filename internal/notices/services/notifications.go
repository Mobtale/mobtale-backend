package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/notices/models"
	"github.com/Mobtale/mobtale-backend/internal/notices/repository"
	"github.com/Mobtale/mobtale-backend/internal/notices/rules"
)

// Notifications is one newest-first page of the viewer's notifications, with
// how many arrived since they last marked all read.
func (n *Notices) Notifications(ctx context.Context, viewer models.Viewer, req models.PageRequest) (models.NotificationPage, error) {
	after, err := rules.DecodeCursor(req.Cursor)
	if err != nil {
		return models.NotificationPage{}, err
	}
	size := rules.PageSize(req.Limit, n.settings.PageSizeDefault, n.settings.PageSizeMax)
	items, err := repository.ListNotifications(ctx, n.pool, viewer.Owner, after, size+1)
	if err != nil {
		return models.NotificationPage{}, fmt.Errorf("list notifications: %w", err)
	}
	unread, err := repository.CountUnread(ctx, n.pool, viewer.Owner, viewer.UserID)
	if err != nil {
		return models.NotificationPage{}, fmt.Errorf("count unread: %w", err)
	}
	page := models.NotificationPage{Items: items, UnreadCount: unread}
	if len(items) > size {
		page.Items = items[:size]
		last := page.Items[size-1]
		page.NextCursor = rules.EncodeCursor(models.PageCursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	return page, nil
}
