package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	adminmodels "github.com/Mobtale/mobtale-backend/internal/admin/models"
	adminservices "github.com/Mobtale/mobtale-backend/internal/admin/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
)

func NewAdmin(pool *pgxpool.Pool, cfg config.Admin) *adminservices.Admin {
	return adminservices.NewAdmin(pool, adminmodels.Settings{
		BootstrapToken: cfg.Token, PageSizeDefault: cfg.PageSizeDefault, PageSizeMax: cfg.PageSizeMax,
		SessionTTL: cfg.SessionTTL, InviteTTL: cfg.InviteTTL,
		SignInMaxFailures: cfg.SignInMaxFailures, SignInLockout: cfg.SignInLockout,
		PasswordCost: passwordCost,
	})
}
