package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	tenancymodels "github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	tenancyservices "github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

// Tenant lists are admin lists, so they share the admin page sizes.
func newTenancy(pool *pgxpool.Pool, cfg config.Config) *tenancyservices.Tenancy {
	return tenancyservices.NewTenancy(pool, tenancymodels.Settings{
		PageSizeDefault: cfg.Admin.PageSizeDefault,
		PageSizeMax:     cfg.Admin.PageSizeMax,
	})
}
