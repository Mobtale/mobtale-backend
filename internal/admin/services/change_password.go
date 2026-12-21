package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
	"github.com/Mobtale/mobtale-backend/internal/admin/rules"
)

// ChangePassword sets a new password after checking the current one, and
// signs the user out everywhere but the session that asked.
func (a *Admin) ChangePassword(ctx context.Context, actor models.Actor, sessionToken, current, next string, now time.Time) error {
	if err := rules.CheckPassword(next); err != nil {
		return err
	}
	nextHash, err := rules.HashPassword(next, a.settings.PasswordCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	keep := ""
	if strings.HasPrefix(sessionToken, models.SessionTokenPrefix) {
		keep = rules.HashToken(sessionToken)
	}
	return pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		hash, err := repository.FindPasswordHash(ctx, tx, actor.ID)
		if err != nil {
			return err
		}
		if hash == "" {
			return models.ErrNoPassword
		}
		if !rules.PasswordMatches(hash, current) {
			return models.ErrWrongPassword
		}
		if err := repository.SetPassword(ctx, tx, actor.ID, nextHash); err != nil {
			return fmt.Errorf("set password: %w", err)
		}
		return repository.DeleteUserSessions(ctx, tx, actor.ID, keep)
	})
}
