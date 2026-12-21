package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	supportmodels "github.com/Mobtale/mobtale-backend/internal/support/models"
	supportservices "github.com/Mobtale/mobtale-backend/internal/support/services"
)

// Ticket lists are dashboard lists, so they share the admin page sizes. Each
// side of a ticket is told of the other's messages in its dashboard.
func NewSupport(pool *pgxpool.Pool, admin config.Admin) *supportservices.Support {
	return supportservices.NewSupport(pool, SupportNotifications{Notices: NewNotices(pool, admin)}, supportmodels.Settings{
		PageSizeDefault: admin.PageSizeDefault,
		PageSizeMax:     admin.PageSizeMax,
	})
}
