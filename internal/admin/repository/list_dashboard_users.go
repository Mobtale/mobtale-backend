package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

const listDashboardUsersSQL = `SELECT ` + dashboardUserColumns + `
	FROM dashboard_users WHERE id > $1 ORDER BY id LIMIT $2`

func ListDashboardUsers(ctx context.Context, q Querier, after string, limit int) ([]models.DashboardUser, error) {
	rows, err := q.Query(ctx, listDashboardUsersSQL, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := []models.DashboardUser{}
	for rows.Next() {
		u, err := scanDashboardUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}
