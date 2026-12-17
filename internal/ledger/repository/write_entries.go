package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

const insertEntrySQL = `INSERT INTO ledger_entries (transaction_id, account_id, amount) VALUES ($1, $2, $3)`

const addToBalanceSQL = `UPDATE ledger_accounts SET balance = balance + $1 WHERE id = $2`

func WriteEntries(ctx context.Context, tx pgx.Tx, transactionID int64, entries []models.Entry, netChange map[int64]int64) error {
	batch := &pgx.Batch{}
	for _, e := range entries {
		batch.Queue(insertEntrySQL, transactionID, e.AccountID, e.Amount)
	}
	for accountID, delta := range netChange {
		if delta != 0 {
			batch.Queue(addToBalanceSQL, delta, accountID)
		}
	}
	return tx.SendBatch(ctx, batch).Close()
}
