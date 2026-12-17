package services

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

// PostInTx posts inside a transaction the caller owns, so the money moves
// together with the caller's own changes or not at all. It follows Post's
// idempotency rules. On any error the caller must roll back, since part of
// the post may already be written.
func (l *Ledger) PostInTx(ctx context.Context, tx pgx.Tx, req models.PostRequest) (models.PostResult, error) {
	return postIn(ctx, tx, req)
}
