package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

// The team of one brand or one publisher, disabled users included, oldest first.
const listTeamSQL = `
	SELECT ` + dashboardUserColumns + `
	FROM dashboard_users
	WHERE ($1 <> '' AND brand_id = $1) OR ($2 <> '' AND publisher_id = $2)
	ORDER BY created_at, id`

func ListTeam(ctx context.Context, q Querier, brandID, publisherID string) ([]models.DashboardUser, error) {
	rows, err := q.Query(ctx, listTeamSQL, brandID, publisherID)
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
