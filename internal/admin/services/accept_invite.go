package services

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
	"github.com/Mobtale/mobtale-backend/internal/admin/rules"
)

// AcceptInvite sets the password of an invited user whose email and code
// match an invite that has not expired, uses the code up and starts a
// session. A wrong code counts as a failed sign-in.
func (a *Admin) AcceptInvite(ctx context.Context, email, code, password string, now time.Time) (models.Session, error) {
	if err := rules.CheckPassword(password); err != nil {
		return models.Session{}, err
	}
	normalized, err := rules.NormalizeEmail(email)
	if err != nil {
		return models.Session{}, models.ErrInvalidInvite
	}
	passwordHash, err := rules.HashPassword(password, a.settings.PasswordCost)
	if err != nil {
		return models.Session{}, fmt.Errorf("hash password: %w", err)
	}
	var session models.Session
	failed := false
	err = pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		account, err := repository.FindSignInAccount(ctx, tx, normalized)
		if errors.Is(err, models.ErrInvalidCredentials) {
			failed = true
			return nil
		}
		if err != nil {
			return fmt.Errorf("find sign-in account: %w", err)
		}
		locked := account.LockedUntil != nil && account.LockedUntil.After(now)
		expired := account.InviteExpiresAt == nil || !account.InviteExpiresAt.After(now)
		matches := subtle.ConstantTimeCompare([]byte(account.InviteCodeHash), []byte(rules.InviteCodeHash(code))) == 1
		if locked || account.InviteCodeHash == "" || expired || !matches {
			failed = true
			if locked || account.InviteCodeHash == "" {
				return nil
			}
			return repository.RecordFailedSignIn(ctx, tx, account.User.ID, a.settings.SignInMaxFailures, now.Add(a.settings.SignInLockout))
		}
		if err := repository.SetPassword(ctx, tx, account.User.ID, passwordHash); err != nil {
			return fmt.Errorf("set password: %w", err)
		}
		session, err = a.startSession(ctx, tx, account.User, now)
		return err
	})
	if err != nil {
		return models.Session{}, err
	}
	if failed {
		return models.Session{}, models.ErrInvalidInvite
	}
	return session, nil
}
