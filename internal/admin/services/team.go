package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
)

// Team lists the people of the actor's own brand or publisher, disabled ones included.
func (a *Admin) Team(ctx context.Context, actor models.Actor) ([]models.DashboardUser, error) {
	if actor.Role != models.RoleBrand && actor.Role != models.RolePublisher {
		return nil, models.ErrForbidden
	}
	users, err := repository.ListTeam(ctx, a.pool, actor.BrandID, actor.PublisherID)
	if err != nil {
		return nil, fmt.Errorf("list team: %w", err)
	}
	return users, nil
}
