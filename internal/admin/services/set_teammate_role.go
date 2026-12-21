package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
	"github.com/Mobtale/mobtale-backend/internal/admin/rules"
)

// SetTeammateRole is an owner giving someone on their team another role. The
// last active owner stays an owner.
func (a *Admin) SetTeammateRole(ctx context.Context, owner models.Actor, userID, teamRole string) (models.DashboardUser, error) {
	if !rules.IsTeamRole(teamRole) {
		return models.DashboardUser{}, models.ErrInvalidTeamRole
	}
	var updated models.DashboardUser
	err := pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		u, err := teammateInTx(ctx, tx, owner, userID)
		if err != nil {
			return err
		}
		if teamRole != models.TeamOwner {
			if err := keepsAnOwner(ctx, tx, u); err != nil {
				return err
			}
		}
		updated, err = repository.SetTeamRole(ctx, tx, u.ID, teamRole)
		if err != nil {
			return fmt.Errorf("set team role: %w", err)
		}
		return nil
	})
	return updated, err
}
