package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/reconciliation/models"
)

// scanIssues runs a query whose rows are (ref, detail) and names each row
// with the check.
func scanIssues(ctx context.Context, q Querier, check, sql string, args ...any) ([]models.Issue, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var issues []models.Issue
	for rows.Next() {
		i := models.Issue{Check: check}
		if err := rows.Scan(&i.Ref, &i.Detail); err != nil {
			return nil, err
		}
		issues = append(issues, i)
	}
	return issues, rows.Err()
}
