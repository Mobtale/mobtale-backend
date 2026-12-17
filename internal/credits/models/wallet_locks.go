package models

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// WalletLocks takes the lock reservations and confirmations take on a user's
// wallet, until tx ends. Redemption provides it.
type WalletLocks interface {
	LockWallet(ctx context.Context, tx pgx.Tx, partnerUserID string) error
}
