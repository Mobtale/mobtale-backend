package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
	"github.com/Mobtale/mobtale-backend/internal/admin/rules"
)

// teammateInTx locks the owner's team and returns one user of it; anyone
// else reads as not found. The owner is checked again under the lock, since
// another owner may have changed their role since they signed in.
func teammateInTx(ctx context.Context, tx pgx.Tx, owner models.Actor, userID string) (models.DashboardUser, error) {
	if !rules.IsTeamOwner(owner) {
		return models.DashboardUser{}, models.ErrNotTeamOwner
	}
	if err := repository.LockTeam(ctx, tx, owner.BrandID, owner.PublisherID); err != nil {
		return models.DashboardUser{}, fmt.Errorf("lock team: %w", err)
	}
	u, err := repository.FindDashboardUser(ctx, tx, userID)
	if err != nil {
		return models.DashboardUser{}, err
	}
	if !rules.SameTeam(owner, u) {
		return models.DashboardUser{}, models.ErrUserNotFound
	}
	self, err := repository.FindDashboardUser(ctx, tx, owner.ID)
	if errors.Is(err, models.ErrUserNotFound) {
		return models.DashboardUser{}, models.ErrNotTeamOwner
	}
	if err != nil {
		return models.DashboardUser{}, err
	}
	if self.TeamRole != models.TeamOwner || self.DisabledAt != nil || !rules.SameTeam(owner, self) {
		return models.DashboardUser{}, models.ErrNotTeamOwner
	}
	return u, nil
}
