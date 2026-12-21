package services

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
)

// DisableTeammate is an owner turning someone on their team off: their
// sessions end at once. Owners can't turn themselves off.
func (a *Admin) DisableTeammate(ctx context.Context, owner models.Actor, userID string, now time.Time) (models.DashboardUser, error) {
	if userID == owner.ID {
		return models.DashboardUser{}, models.ErrOwnAccount
	}
	var disabled models.DashboardUser
	err := pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		u, err := teammateInTx(ctx, tx, owner, userID)
		if err != nil {
			return err
		}
		if err := keepsAnOwner(ctx, tx, u); err != nil {
			return err
		}
		disabled, err = repository.DisableDashboardUser(ctx, tx, u.ID, now.UTC().Truncate(time.Microsecond))
		if err != nil {
			return fmt.Errorf("disable teammate: %w", err)
		}
		return repository.DeleteUserSessions(ctx, tx, u.ID, "")
	})
	return disabled, err
}
