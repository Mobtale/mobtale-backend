package repository

import (
	"context"
	"strconv"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

const findUnbalancedTransactionsSQL = `
	SELECT transaction_id, SUM(amount)
	FROM ledger_entries
	GROUP BY transaction_id
	HAVING SUM(amount) <> 0`

func FindUnbalancedTransactions(ctx context.Context, q Querier) ([]models.IntegrityIssue, error) {
	rows, err := q.Query(ctx, findUnbalancedTransactionsSQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var issues []models.IntegrityIssue
	for rows.Next() {
		var id, sum int64
		if err := rows.Scan(&id, &sum); err != nil {
			return nil, err
		}
		issues = append(issues, models.IntegrityIssue{
			Kind: models.IssueUnbalancedTransaction, ID: id, Detail: "sum=" + strconv.FormatInt(sum, 10),
		})
	}
	return issues, rows.Err()
}
