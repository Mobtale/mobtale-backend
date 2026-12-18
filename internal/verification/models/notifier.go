package models

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Notifier reports a paid completion in the same transaction as the payment,
// so the partner hears about it if and only if it commits. internal/app wires
// it to webhooks; it is nil when webhooks are off.
type Notifier interface {
	EngagementVerified(ctx context.Context, tx pgx.Tx, v VerifiedEngagement) error
}
