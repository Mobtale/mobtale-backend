package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
)

const findTransactionByKeySQL = `SELECT id, request_hash FROM ledger_transactions WHERE idempotency_key = $1`

func FindTransactionByKey(ctx context.Context, tx pgx.Tx, key string) (transactionID int64, fingerprint string, err error) {
	err = tx.QueryRow(ctx, findTransactionByKeySQL, key).Scan(&transactionID, &fingerprint)
	return transactionID, fingerprint, err
}
