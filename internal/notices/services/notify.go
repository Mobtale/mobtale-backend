package services

import (
	"context"
	"fmt"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/notices/models"
	"github.com/Mobtale/mobtale-backend/internal/notices/repository"
	"github.com/Mobtale/mobtale-backend/internal/notices/rules"
)

// Notify writes a notification inside q, which may be the caller's own
// transaction, so it is kept only if what it tells about is.
func (n *Notices) Notify(ctx context.Context, q repository.Querier, note models.NewNotification, now time.Time) error {
	err := repository.InsertNotification(ctx, q, models.Notification{
		ID:        rules.NewID(models.IDPrefixNotification),
		Owner:     note.Owner,
		Kind:      note.Kind,
		Title:     note.Title,
		Body:      note.Body,
		Link:      note.Link,
		CreatedAt: now.UTC().Truncate(time.Microsecond),
	}, note.DedupeKey)
	if err != nil {
		return fmt.Errorf("insert notification: %w", err)
	}
	return nil
}
