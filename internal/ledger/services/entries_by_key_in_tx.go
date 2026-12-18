package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
	"github.com/Mobtale/mobtale-backend/internal/ledger/repository"
)

// EntriesByKeyInTx reads the entries a transaction posted, inside a
// transaction the caller owns, so it can be reversed exactly.
func (l *Ledger) EntriesByKeyInTx(ctx context.Context, tx pgx.Tx, key string) ([]models.Entry, error) {
	entries, err := repository.FindEntriesByKey(ctx, tx, key)
	if err != nil {
		return nil, fmt.Errorf("read entries: %w", err)
	}
	if len(entries) == 0 {
		return nil, models.ErrTransactionNotFound
	}
	return entries, nil
}
