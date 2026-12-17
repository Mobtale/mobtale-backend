package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

// $2 = 0 means from the newest entry.
const findAccountHistorySQL = `
	SELECT e.id, t.id, t.kind, e.amount, t.metadata, e.created_at
	FROM ledger_entries e JOIN ledger_transactions t ON t.id = e.transaction_id
	WHERE e.account_id = $1 AND ($2 = 0 OR e.id < $2)
	ORDER BY e.id DESC
	LIMIT $3`

// FindAccountHistory returns up to limit entries on the account, newest
// first, older than beforeEntryID when it is set.
func FindAccountHistory(ctx context.Context, q Querier, accountID, beforeEntryID int64, limit int) ([]models.HistoryEntry, error) {
	rows, err := q.Query(ctx, findAccountHistorySQL, accountID, beforeEntryID, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.HistoryEntry, error) {
		var h models.HistoryEntry
		err := row.Scan(&h.EntryID, &h.TransactionID, &h.Kind, &h.Amount, &h.Metadata, &h.CreatedAt)
		return h, err
	})
}
