package repository

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

const findBalanceMismatchesSQL = `
	SELECT a.id, a.balance, COALESCE(SUM(e.amount), 0)
	FROM ledger_accounts a
	LEFT JOIN ledger_entries e ON e.account_id = a.id
	GROUP BY a.id, a.balance
	HAVING a.balance <> COALESCE(SUM(e.amount), 0)`

func FindBalanceMismatches(ctx context.Context, q Querier) ([]models.IntegrityIssue, error) {
	rows, err := q.Query(ctx, findBalanceMismatchesSQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var issues []models.IntegrityIssue
	for rows.Next() {
		var id, cached, fromEntries int64
		if err := rows.Scan(&id, &cached, &fromEntries); err != nil {
			return nil, err
		}
		issues = append(issues, models.IntegrityIssue{
			Kind: models.IssueBalanceMismatch, ID: id, Detail: fmt.Sprintf("cached=%d entries=%d", cached, fromEntries),
		})
	}
	return issues, rows.Err()
}
