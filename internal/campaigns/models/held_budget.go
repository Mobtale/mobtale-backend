package models

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// HeldBudget tells campaigns how much of a campaign's budget is still
// promised to users who may complete a gig. It takes the campaign's budget
// lock until tx ends, so the answer holds for the rest of the transaction.
// Decisioning provides it.
type HeldBudget interface {
	HeldPaiseInTx(ctx context.Context, tx pgx.Tx, campaignID string) (int64, error)
}
