package services

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/payouts/models"
	"github.com/Mobtale/mobtale-backend/internal/payouts/repository"
	"github.com/Mobtale/mobtale-backend/internal/payouts/rules"
)

// PayOut records a transfer already sent to a publisher and moves its amount
// into settlement, out of what the publisher's users redeemed first and then
// out of its revenue share, in one transaction. The same payoutRef with the
// same amount returns the first payout; with another amount it is
// ErrPayoutRefReused. A payout larger than what is owed now is
// ErrExceedsPayable and records nothing.
func (s *Payouts) PayOut(ctx context.Context, publisherID, payoutRef string, amountPaise int64, now time.Time) (models.Payout, error) {
	if err := rules.ValidatePayout(payoutRef, amountPaise); err != nil {
		return models.Payout{}, err
	}
	p := models.Payout{
		ID: rules.NewPayoutID(), PublisherID: publisherID, PayoutRef: payoutRef, AmountPaise: amountPaise,
		CreatedAt: now.UTC().Truncate(time.Microsecond),
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := repository.LockPublisherPayouts(ctx, tx, publisherID); err != nil {
			return fmt.Errorf("lock payouts: %w", err)
		}
		inserted, err := repository.InsertPayout(ctx, tx, p)
		if err != nil {
			return err
		}
		accounts, err := s.owedAccountsInTx(ctx, tx, publisherID)
		if err != nil {
			return err
		}
		redeemed, payable, err := s.owedInTx(ctx, tx, accounts)
		if err != nil {
			return err
		}
		if !inserted {
			existing, err := repository.FindPayout(ctx, tx, publisherID, payoutRef)
			if err != nil {
				return fmt.Errorf("find payout: %w", err)
			}
			if existing.AmountPaise != amountPaise {
				return models.ErrPayoutRefReused
			}
			p = existing
			p.Replayed = true
			p.OwedPaise = redeemed + payable
			return nil
		}
		if amountPaise > redeemed+payable {
			return models.ErrExceedsPayable
		}
		fromRedeemed, fromPayable := rules.SplitPayout(amountPaise, redeemed)
		if err := s.post(ctx, tx, p, accounts, fromRedeemed, fromPayable); err != nil {
			return err
		}
		p.OwedPaise = redeemed + payable - amountPaise
		if s.notifier != nil {
			return s.notifier.PayoutRecorded(ctx, tx, p)
		}
		return nil
	})
	if err != nil {
		return models.Payout{}, err
	}
	return p, nil
}
