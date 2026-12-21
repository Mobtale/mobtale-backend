package services

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
	"github.com/Mobtale/mobtale-backend/internal/admin/rules"
)

// teammateInTx locks a user of the owner's own team; anyone else reads as not found.
func teammateInTx(ctx context.Context, tx pgx.Tx, owner models.Actor, userID string) (models.DashboardUser, error) {
	if !rules.IsTeamOwner(owner) {
		return models.DashboardUser{}, models.ErrNotTeamOwner
	}
	u, err := repository.FindDashboardUser(ctx, tx, userID)
	if err != nil {
		return models.DashboardUser{}, err
	}
	if !rules.SameTeam(owner, u) {
		return models.DashboardUser{}, models.ErrUserNotFound
	}
	return u, nil
}
