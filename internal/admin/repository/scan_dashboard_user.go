package repository

import (
	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

func scanDashboardUser(row pgx.Row) (models.DashboardUser, error) {
	var u models.DashboardUser
	err := row.Scan(&u.ID, &u.Name, &u.Role, &u.BrandID, &u.PublisherID, &u.TokenPrefix, &u.CreatedAt, &u.DisabledAt,
		&u.Email, &u.TeamRole, &u.Invited)
	return u, err
}
