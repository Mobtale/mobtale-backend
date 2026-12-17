package services

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/redemption/repository"
)

// LockWallet holds the lock reservations and confirmations take on a user's
// wallet until tx ends, so other wallet changes cannot run between a
// reservation's check and its spend.
func (s *Redemptions) LockWallet(ctx context.Context, tx pgx.Tx, partnerUserID string) error {
	return repository.LockUserWallet(ctx, tx, partnerUserID)
}
