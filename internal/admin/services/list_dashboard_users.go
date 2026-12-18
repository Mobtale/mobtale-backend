package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
	"github.com/Mobtale/mobtale-backend/internal/admin/rules"
)

func (a *Admin) ListDashboardUsers(ctx context.Context, f models.DashboardUserFilter) (models.DashboardUserPage, error) {
	limit := rules.PageSize(f.Limit, a.settings.PageSizeDefault, a.settings.PageSizeMax)
	// One extra row says whether another page follows.
	users, err := repository.ListDashboardUsers(ctx, a.pool, f.After, limit+1)
	if err != nil {
		return models.DashboardUserPage{}, fmt.Errorf("list dashboard users: %w", err)
	}
	page := models.DashboardUserPage{Users: users}
	if len(users) > limit {
		page.Users = users[:limit]
		page.NextAfter = page.Users[limit-1].ID
	}
	return page, nil
}
