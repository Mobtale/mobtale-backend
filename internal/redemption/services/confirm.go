package services

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/redemption/models"
)

// Confirm spends a reservation's credits through the ledger, once. A
// confirmed redemption is returned unchanged; a cancelled or expired one is
// ErrNotReserved.
func (s *Redemptions) Confirm(ctx context.Context, c models.Caller, id string, now time.Time) (models.Redemption, error) {
	return s.decide(ctx, c, id, now, func(ctx context.Context, tx pgx.Tx, r models.Redemption, status string) (string, error) {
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
			return models.StatusConfirmed, nil
		default:
			return "", models.ErrNotReserved
		}
	})
}
