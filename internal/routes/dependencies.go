package routes

import (
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	campaignservices "github.com/Mobtale/mobtale-backend/internal/campaigns/services"
	decisioningservices "github.com/Mobtale/mobtale-backend/internal/decisioning/services"
	eventservices "github.com/Mobtale/mobtale-backend/internal/events/services"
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
	// Decisioning is nil when no delivery signing key is set; ad requests are then off.
	Decisioning   *decisioningservices.Decisioning
	Events        *eventservices.Events
	MinSDKVersion sdkclient.Version
}
