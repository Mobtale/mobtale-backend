package models

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Users is session, wired by internal/app. It never creates a user: found is
// false for a user the partner has never sent. An invalid ref is
// ErrInvalidPartnerUserRef.
type Users interface {
	FindPartnerUserID(ctx context.Context, c Caller, partnerUserRef string) (id string, found bool, err error)
}

// Wallet is credits, wired by internal/app.
type Wallet interface {
	// BalancePaise is everything in the user's wallet, reserved or not.
	BalancePaise(ctx context.Context, partnerUserID string) (int64, error)
	// Spend takes a confirmed redemption out of the wallet inside the
	// caller's transaction, once per redemption.
	Spend(ctx context.Context, tx pgx.Tx, s Spend) error
}
