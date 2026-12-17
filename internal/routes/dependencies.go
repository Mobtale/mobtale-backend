package routes

import (
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	campaignservices "github.com/Mobtale/mobtale-backend/internal/campaigns/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/sdkclient"
	sessionservices "github.com/Mobtale/mobtale-backend/internal/session/services"
	tenancyservices "github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

type Dependencies struct {
	Pool             *pgxpool.Pool
	ReadinessTimeout time.Duration
	MaxBodyBytes     int64
	AdminToken       string
	Tenancy          *tenancyservices.Tenancy
	Sessions         *sessionservices.Sessions
	Campaigns        *campaignservices.Campaigns
	MinSDKVersion    sdkclient.Version
}
