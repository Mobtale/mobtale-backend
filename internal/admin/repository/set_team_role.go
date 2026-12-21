package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

const setTeamRoleSQL = `UPDATE dashboard_users SET team_role = $2 WHERE id = $1 RETURNING ` + dashboardUserColumns

func SetTeamRole(ctx context.Context, q Querier, id, teamRole string) (models.DashboardUser, error) {
	return scanDashboardUser(q.QueryRow(ctx, setTeamRoleSQL, id, teamRole))
}
