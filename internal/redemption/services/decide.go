package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/redemption/models"
	"github.com/Mobtale/mobtale-backend/internal/redemption/repository"
	"github.com/Mobtale/mobtale-backend/internal/redemption/rules"
)

// decision is what confirm or cancel does with a redemption whose status
// (at now) is given. It returns the status to store, or "" to store nothing,
// and the error to answer with.
type decision func(ctx context.Context, tx pgx.Tx, r models.Redemption, status string) (string, error)

// decide runs one confirm or cancel: it finds the caller's redemption, locks
// the user's wallet and the redemption, and stores what d decides. A
// reservation found past its expiry is stored as expired even when d refuses
// it, so the answer and the row agree.
func (s *Redemptions) decide(ctx context.Context, c models.Caller, id string, now time.Time, d decision) (models.Redemption, error) {
	found, err := repository.FindRedemption(ctx, s.pool, id)
	if err != nil {
		return models.Redemption{}, err
	}
	if !rules.IsOwnedBy(found, c) {
		return models.Redemption{}, models.ErrNotFound
	}
	var result models.Redemption
	var refusal error
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := repository.LockUserWallet(ctx, tx, found.PartnerUserID); err != nil {
			return err
		}
		r, err := repository.LockRedemption(ctx, tx, id)
		if err != nil {
			return err
		}
		status := rules.StatusAt(r, now)
		next, decideErr := d(ctx, tx, r, status)
		if status == models.StatusExpired && r.Status == models.StatusReserved && next == "" {
			next = models.StatusExpired
		}
		if next != "" {
			if err := repository.DecideRedemption(ctx, tx, r.ID, next, now); err != nil {
				return err
			}
			r.Status, r.DecidedAt = next, &now
		}
		r.Status = rules.StatusAt(r, now)
		result, refusal = r, decideErr
		if decideErr != nil && !errors.Is(decideErr, models.ErrNotReserved) {
			return decideErr
		}
		return nil
	})
	if err != nil {
		return models.Redemption{}, fmt.Errorf("decide redemption: %w", err)
	}
	if refusal != nil {
		return models.Redemption{}, refusal
	}
	return result, nil
}
