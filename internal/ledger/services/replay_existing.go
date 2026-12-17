package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
	"github.com/Mobtale/mobtale-backend/internal/ledger/repository"
)

func replayExisting(ctx context.Context, tx pgx.Tx, key, fingerprint string) (models.PostResult, error) {
	transactionID, storedFingerprint, err := repository.FindTransactionByKey(ctx, tx, key)
	if err != nil {
		return models.PostResult{}, fmt.Errorf("load existing transaction: %w", err)
	}
	if storedFingerprint != fingerprint {
		return models.PostResult{}, models.ErrIdempotencyConflict
	}
	return models.PostResult{TransactionID: transactionID, Replayed: true}, nil
}
