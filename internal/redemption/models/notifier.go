package models

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// Notifier reports a confirmed redemption in the same transaction as the
// spend. internal/app wires it to webhooks; it is nil when webhooks are off.
type Notifier interface {
	CreditsRedeemed(ctx context.Context, tx pgx.Tx, r Redemption, confirmedAt time.Time) error
}
