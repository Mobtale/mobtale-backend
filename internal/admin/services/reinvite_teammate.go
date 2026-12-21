package services

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
	"github.com/Mobtale/mobtale-backend/internal/admin/rules"
)

// ReinviteTeammate gives someone who has not set a password yet a new code;
// the old one stops working.
func (a *Admin) ReinviteTeammate(ctx context.Context, owner models.Actor, userID string, now time.Time) (models.IssuedInvite, error) {
	var issued models.IssuedInvite
	err := pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		u, err := teammateInTx(ctx, tx, owner, userID)
		if err != nil {
			return err
		}
		if !u.Invited || u.DisabledAt != nil {
			return models.ErrNotInvited
		}
		code, expiresAt := rules.NewInviteCode(), now.UTC().Truncate(time.Microsecond).Add(a.settings.InviteTTL)
		if err := repository.SetInvite(ctx, tx, u.ID, rules.InviteCodeHash(code), expiresAt); err != nil {
			return fmt.Errorf("set invite: %w", err)
		}
		issued = models.IssuedInvite{User: u, Code: code, ExpiresAt: expiresAt}
		return nil
	})
	return issued, err
}
