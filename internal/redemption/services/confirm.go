package services

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/redemption/models"
	"github.com/Mobtale/mobtale-backend/internal/redemption/repository"
	"github.com/Mobtale/mobtale-backend/internal/redemption/rules"
)

// Confirm spends a reservation's credits through the ledger, once, and
// writes the partner's credits.redeemed webhook in the same transaction. A
// confirmed redemption is returned unchanged; a cancelled or expired one is
// ErrNotReserved. orderTotalPaise, when given, is kept with the redemption
// the first time it is confirmed; a repeat confirm changes nothing.
func (s *Redemptions) Confirm(ctx context.Context, c models.Caller, id string, orderTotalPaise *int64, now time.Time) (models.Redemption, error) {
	if err := rules.CheckOrderTotal(orderTotalPaise); err != nil {
		return models.Redemption{}, err
	}
	confirmed, err := s.decide(ctx, c, id, now, func(ctx context.Context, tx pgx.Tx, r models.Redemption, status string) (string, error) {
		switch status {
		case models.StatusConfirmed:
			return "", nil
		case models.StatusReserved:
			err := s.wallet.Spend(ctx, tx, models.Spend{
				RedemptionID: r.ID, PartnerUserID: r.PartnerUserID, PublisherID: r.PublisherID,
				OrderRef: r.OrderRef, AmountPaise: r.AmountPaise,
			})
			if err != nil {
				return "", err
			}
			if orderTotalPaise != nil {
				if err := repository.SetOrderTotal(ctx, tx, r.ID, *orderTotalPaise); err != nil {
					return "", fmt.Errorf("set order total: %w", err)
				}
			}
			if s.notifier != nil {
				if err := s.notifier.CreditsRedeemed(ctx, tx, r, now); err != nil {
					return "", fmt.Errorf("report redemption: %w", err)
				}
			}
			return models.StatusConfirmed, nil
		default:
			return "", models.ErrNotReserved
		}
	})
	if err != nil || orderTotalPaise == nil {
		return confirmed, err
	}
	stored, err := repository.FindRedemption(ctx, s.pool, confirmed.ID)
	if err != nil {
		return models.Redemption{}, fmt.Errorf("read order total: %w", err)
	}
	confirmed.OrderTotalPaise = stored.OrderTotalPaise
	return confirmed, nil
}
