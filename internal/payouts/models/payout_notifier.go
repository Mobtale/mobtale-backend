package models

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// PayoutNotifier tells a publisher a payout was recorded, inside the payout's
// own transaction. It is not told again when the same payout is replayed.
type PayoutNotifier interface {
	PayoutRecorded(ctx context.Context, tx pgx.Tx, p Payout) error
}
