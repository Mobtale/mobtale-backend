package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
	"github.com/Mobtale/mobtale-backend/internal/admin/rules"
)

// SignIn starts a session for a matching email and password. Every failure
// reads the same, ErrInvalidCredentials, and SignInMaxFailures wrong
// passwords in a row lock the account for SignInLockout. The failure is kept
// even though the sign-in fails.
func (a *Admin) SignIn(ctx context.Context, email, password string, now time.Time) (models.Session, error) {
	normalized, err := rules.NormalizeEmail(email)
	if err != nil {
		rules.PasswordMatches("", password)
		return models.Session{}, models.ErrInvalidCredentials
	}
	var session models.Session
	failed := false
	err = pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		account, err := repository.FindSignInAccount(ctx, tx, normalized)
		if errors.Is(err, models.ErrInvalidCredentials) {
			rules.PasswordMatches("", password)
			failed = true
			return nil
		}
		if err != nil {
			return fmt.Errorf("find sign-in account: %w", err)
		}
		if account.LockedUntil != nil && account.LockedUntil.After(now) {
			rules.PasswordMatches("", password)
			failed = true
			return nil
		}
		if !rules.PasswordMatches(account.PasswordHash, password) {
			failed = true
			return repository.RecordFailedSignIn(ctx, tx, account.User.ID, a.settings.SignInMaxFailures, now.Add(a.settings.SignInLockout))
		}
		if err := repository.ClearFailedSignIns(ctx, tx, account.User.ID); err != nil {
			return fmt.Errorf("clear failed sign-ins: %w", err)
		}
		session, err = a.startSession(ctx, tx, account.User, now)
		return err
	})
	if err != nil {
		return models.Session{}, err
	}
	if failed {
		return models.Session{}, models.ErrInvalidCredentials
	}
	return session, nil
}
