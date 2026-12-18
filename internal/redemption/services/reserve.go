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

// Reserve holds a user's credits for a partner order. The orderRef is the
// idempotency key: the same order for the same user and amount returns the
// first reservation (Created false); anything else on that orderRef is
// ErrIdempotencyConflict. Only available credits, the wallet minus what open
// reservations hold, can be reserved.
func (s *Redemptions) Reserve(ctx context.Context, c models.Caller, req models.ReserveRequest, now time.Time) (models.Reserved, error) {
	if err := rules.ValidateReserveRequest(req); err != nil {
		return models.Reserved{}, err
	}
	amountPaise, err := rules.AmountPaise(req.AmountCredits, s.settings.CreditValuePaise)
	if err != nil {
		return models.Reserved{}, err
	}
	userID, found, err := s.users.FindPartnerUserID(ctx, c, req.PartnerUserRef)
	if err != nil {
		return models.Reserved{}, err
	}
	if !found {
		return models.Reserved{}, s.unknownUserOrder(ctx, c, req.OrderRef)
	}
	createdAt := now.Truncate(time.Microsecond)
	r := models.Redemption{
		ID: rules.NewRedemptionID(), PublisherID: c.PublisherID, Environment: c.Environment, PartnerUserID: userID,
		OrderRef: req.OrderRef, AmountCredits: req.AmountCredits, AmountPaise: amountPaise,
		Status: models.StatusReserved, CreatedAt: createdAt, ExpiresAt: createdAt.Add(s.settings.TTL),
	}
	var reserved models.Reserved
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := repository.LockUserWallet(ctx, tx, userID); err != nil {
			return err
		}
		if earlier, ok, err := s.earlierOrder(ctx, tx, c, req, userID, now); err != nil || ok {
			reserved = earlier
			return err
		}
		if err := s.checkAvailable(ctx, tx, userID, amountPaise, now); err != nil {
			return err
		}
		inserted, err := repository.InsertRedemption(ctx, tx, r)
		if err != nil {
			return err
		}
		if !inserted {
			// Another user's reservation took this orderRef first.
			return models.ErrIdempotencyConflict
		}
		reserved = models.Reserved{Redemption: r, Created: true}
		return nil
	})
	if err != nil {
		return models.Reserved{}, fmt.Errorf("reserve: %w", err)
	}
	return reserved, nil
}

// earlierOrder answers a repeated orderRef with its first reservation.
func (s *Redemptions) earlierOrder(ctx context.Context, tx pgx.Tx, c models.Caller, req models.ReserveRequest, userID string, now time.Time) (models.Reserved, bool, error) {
	earlier, err := repository.FindRedemptionByOrder(ctx, tx, c, req.OrderRef)
	if errors.Is(err, models.ErrNotFound) {
		return models.Reserved{}, false, nil
	}
	if err != nil {
		return models.Reserved{}, false, err
	}
	if !rules.IsSameOrder(earlier, userID, req.AmountCredits) {
		return models.Reserved{}, false, models.ErrIdempotencyConflict
	}
	earlier.Status = rules.StatusAt(earlier, now)
	return models.Reserved{Redemption: earlier}, true, nil
}

func (s *Redemptions) checkAvailable(ctx context.Context, tx pgx.Tx, userID string, amountPaise int64, now time.Time) error {
	balance, err := s.wallet.BalancePaise(ctx, userID)
	if err != nil {
		return fmt.Errorf("wallet balance: %w", err)
	}
	held, err := repository.ReservedPaise(ctx, tx, userID, now)
	if err != nil {
		return err
	}
	if balance-held < amountPaise {
		return models.ErrInsufficientCredits
	}
	return nil
}

// A user the partner never sent has no credits, unless the orderRef is
// already someone else's.
func (s *Redemptions) unknownUserOrder(ctx context.Context, c models.Caller, orderRef string) error {
	_, err := repository.FindRedemptionByOrder(ctx, s.pool, c, orderRef)
	switch {
	case errors.Is(err, models.ErrNotFound):
		return models.ErrInsufficientCredits
	case err != nil:
		return fmt.Errorf("find order: %w", err)
	default:
		return models.ErrIdempotencyConflict
	}
}
