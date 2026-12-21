package services

import (
	"context"
	"fmt"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/notices/models"
	"github.com/Mobtale/mobtale-backend/internal/notices/repository"
)

// MarkAllRead marks everything up to now read for this one user; teammates
// keep their own unread counts.
func (n *Notices) MarkAllRead(ctx context.Context, viewer models.Viewer, now time.Time) error {
	if err := repository.MarkSeen(ctx, n.pool, viewer.UserID, now.UTC()); err != nil {
		return fmt.Errorf("mark seen: %w", err)
	}
	return nil
}
