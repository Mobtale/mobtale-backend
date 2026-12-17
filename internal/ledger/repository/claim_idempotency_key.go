package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

const claimIdempotencyKeySQL = `
	INSERT INTO ledger_transactions (kind, idempotency_key, request_hash, metadata)
	VALUES ($1, $2, $3, $4)
	ON CONFLICT (idempotency_key) DO NOTHING
	RETURNING id`

// If another transaction holds the key, the insert waits for it to finish, then claims nothing.
func ClaimIdempotencyKey(ctx context.Context, tx pgx.Tx, kind, key, fingerprint string, metadataJSON []byte) (transactionID int64, claimed bool, err error) {
	err = tx.QueryRow(ctx, claimIdempotencyKeySQL, kind, key, fingerprint, metadataJSON).Scan(&transactionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return transactionID, true, nil
}
