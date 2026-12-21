package routes

import (
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	adminservices "github.com/Mobtale/mobtale-backend/internal/admin/services"
	campaignservices "github.com/Mobtale/mobtale-backend/internal/campaigns/services"
	creditservices "github.com/Mobtale/mobtale-backend/internal/credits/services"
	decisioningservices "github.com/Mobtale/mobtale-backend/internal/decisioning/services"
	eventservices "github.com/Mobtale/mobtale-backend/internal/events/services"
	noticeservices "github.com/Mobtale/mobtale-backend/internal/notices/services"
	partnerconfigservices "github.com/Mobtale/mobtale-backend/internal/partnerconfig/services"
	payoutprofileservices "github.com/Mobtale/mobtale-backend/internal/payoutprofile/services"
	payoutservices "github.com/Mobtale/mobtale-backend/internal/payouts/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
	"github.com/Mobtale/mobtale-backend/internal/platform/sdkclient"
	redemptionservices "github.com/Mobtale/mobtale-backend/internal/redemption/services"
	sessionservices "github.com/Mobtale/mobtale-backend/internal/session/services"
	supportservices "github.com/Mobtale/mobtale-backend/internal/support/services"
	tenancyservices "github.com/Mobtale/mobtale-backend/internal/tenancy/services"
	verificationservices "github.com/Mobtale/mobtale-backend/internal/verification/services"
	webhookservices "github.com/Mobtale/mobtale-backend/internal/webhooks/services"
)

type Dependencies struct {
	Pool             *pgxpool.Pool
	ReadinessTimeout time.Duration
	MaxBodyBytes     int64
	AdminToken       string
	Admin            *adminservices.Admin
	Tenancy          *tenancyservices.Tenancy
	Sessions         *sessionservices.Sessions
	Campaigns        *campaignservices.Campaigns
	// Decisioning is nil when no delivery signing key is set; ad requests are then off.
	Decisioning *decisioningservices.Decisioning
	// Verification is nil with decisioning; engagements are then off too.
	Verification   *verificationservices.Verification
	Credits        *creditservices.Credits
	Redemptions    *redemptionservices.Redemptions
	Events         *eventservices.Events
	PartnerConfigs *partnerconfigservices.PartnerConfigs
	Payouts        *payoutservices.Payouts
	Notices        *noticeservices.Notices
	Support        *supportservices.Support
	// PayoutProfiles is nil when no payout profile key is set; its routes are off then.
	PayoutProfiles *payoutprofileservices.PayoutProfiles
	// Webhooks is nil when no webhook signing key is set; endpoints cannot be set then.
	Webhooks      *webhookservices.Webhooks
	MinSDKVersion sdkclient.Version
	// CORS lets the hosted Gig UI call the SDK routes from a browser. The zero
	// value keeps browser calls off.
	CORS httpx.CORSPolicy
}
