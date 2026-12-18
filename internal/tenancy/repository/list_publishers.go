package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

const listPublishersSQL = `
	SELECT id, name, created_at FROM publishers
	WHERE id > $1
	ORDER BY id
	LIMIT $2`

func ListPublishers(ctx context.Context, q Querier, after string, limit int) ([]models.Publisher, error) {
	rows, err := q.Query(ctx, listPublishersSQL, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	publishers := []models.Publisher{}
	for rows.Next() {
		var p models.Publisher
		if err := rows.Scan(&p.ID, &p.Name, &p.CreatedAt); err != nil {
			return nil, err
		}
		publishers = append(publishers, p)
	}
	return publishers, rows.Err()
}
