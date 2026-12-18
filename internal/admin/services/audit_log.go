package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
	"github.com/Mobtale/mobtale-backend/internal/admin/rules"
)

// AuditLog lists entries newest first.
func (a *Admin) AuditLog(ctx context.Context, f models.AuditFilter) (models.AuditPage, error) {
	if f.Before < 0 {
		return models.AuditPage{}, models.ErrInvalidAuditCursor
	}
	limit := rules.PageSize(f.Limit, a.settings.PageSizeDefault, a.settings.PageSizeMax)
	entries, err := repository.ListAuditEntries(ctx, a.pool, f.Before, f.ActorID, limit+1)
	if err != nil {
		return models.AuditPage{}, fmt.Errorf("list audit entries: %w", err)
	}
	page := models.AuditPage{Entries: entries}
	if len(entries) > limit {
		page.Entries = entries[:limit]
		page.NextBefore = page.Entries[limit-1].ID
	}
	return page, nil
}
