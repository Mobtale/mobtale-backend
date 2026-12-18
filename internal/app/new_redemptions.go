package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	creditservices "github.com/Mobtale/mobtale-backend/internal/credits/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	redemptionmodels "github.com/Mobtale/mobtale-backend/internal/redemption/models"
	redemptionservices "github.com/Mobtale/mobtale-backend/internal/redemption/services"
	sessionservices "github.com/Mobtale/mobtale-backend/internal/session/services"
)

func NewRedemptions(pool *pgxpool.Pool, sessions *sessionservices.Sessions, credits *creditservices.Credits, cfg config.Config) *redemptionservices.Redemptions {
	return redemptionservices.NewRedemptions(pool, RedemptionUsers{Sessions: sessions}, RedemptionWallet{Credits: credits},
		redemptionmodels.Settings{TTL: cfg.Redemption.TTL, CreditValuePaise: cfg.Credits.ValuePaise})
}
