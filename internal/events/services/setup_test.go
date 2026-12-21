package services_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/app"
	campaignmodels "github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	campaignservices "github.com/Mobtale/mobtale-backend/internal/campaigns/services"
	decisioningmodels "github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	decisioningservices "github.com/Mobtale/mobtale-backend/internal/decisioning/services"
	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/services"
	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	"github.com/Mobtale/mobtale-backend/internal/platform/db"
	sessionmodels "github.com/Mobtale/mobtale-backend/internal/session/models"
	sessionservices "github.com/Mobtale/mobtale-backend/internal/session/services"
	tenancymodels "github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	tenancyservices "github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

const testDatabaseURLEnv = "MOBTALE_TEST_DATABASE_URL"

var testSigningKey = []byte("events-test-signing-key-0123456789abcdef")

type fixture struct {
	pool        *pgxpool.Pool
	tenancy     *tenancyservices.Tenancy
	campaigns   *campaignservices.Campaigns
	sessions    *sessionservices.Sessions
	decisioning *decisioningservices.Decisioning
	brandID     string
	placementID string
	partner     sessionmodels.Partner
	requester   models.Requester
}

// newFixture sets up a brand, one app with a Video Poll placement and a live
// SDK session, all with fresh ids so tests never clash.
func newFixture(t *testing.T) fixture {
	t.Helper()
	url := os.Getenv(testDatabaseURLEnv)
	if url == "" {
		t.Skip(testDatabaseURLEnv + " not set")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, config.Database{URL: url, MaxConns: 10, MaxConnIdleTime: time.Minute, PingTimeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	tenancy := tenancyservices.NewTenancy(pool, tenancymodels.Settings{PageSizeDefault: 20, PageSizeMax: 100})
	brand := must(tenancy.CreateBrand(ctx, "Mango Fizz"))(t)
	publisher := must(tenancy.CreatePublisher(ctx, "Shoply"))(t)
	application := must(tenancy.CreateApp(ctx, publisher.ID, "Shoply Android", tenancymodels.PlatformAndroid))(t)
	placement := must(tenancy.CreatePlacement(ctx, application.ID, "Earn tab", []string{"video_poll"}))(t)
	credential := must(tenancy.IssueAPICredential(ctx, application.ID, tenancymodels.EnvironmentLive))(t)

	campaigns := campaignservices.NewCampaigns(pool, ledgerservices.NewLedger(pool), tenancy, nil, app.CampaignHeldBudget{}, campaignmodels.Settings{
		CreditValuePaise: 100, DayLocation: time.UTC, PageSizeDefault: 20, PageSizeMax: 100,
	})
	placements := app.DecisioningPlacements{Tenancy: tenancy}
	decisioning := decisioningservices.NewDecisioning(pool, app.DecisioningCampaigns{Campaigns: campaigns}, placements, placements, app.DecisioningControl{Admin: app.NewAdmin(pool, config.Admin{})}, decisioningmodels.Settings{
		MaxGigs: 3, DeliveryTTL: 20 * time.Minute, EmptyRetryAfter: time.Minute, DayLocation: time.UTC,
		SigningKey: testSigningKey, UserDailyCompletionCap: 100, UserCampaignDailyCompletionCap: 100,
		RateWindow: time.Minute, RequestLimit: 1000,
	})
	f := fixture{
		pool: pool, tenancy: tenancy, campaigns: campaigns, decisioning: decisioning,
		sessions:    sessionservices.NewSessions(pool, sessionmodels.Settings{TTL: time.Hour, RateWindow: time.Minute, PerAppLimit: 1000, PerUserLimit: 1000}),
		brandID:     brand.ID,
		placementID: placement.ID,
		partner:     sessionmodels.Partner{PublisherID: publisher.ID, AppID: application.ID, CredentialID: credential.Credential.ID, Environment: tenancymodels.EnvironmentLive},
	}
	f.requester = f.mustRequester(t, "user-1")
	return f
}

func must[T any](v T, err error) func(*testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func (f fixture) mustRequester(t *testing.T, partnerUserRef string) models.Requester {
	t.Helper()
	ctx := context.Background()
	issued := must(f.sessions.CreateSession(ctx, f.partner, partnerUserRef))(t)
	identity := must(f.sessions.AuthenticateSession(ctx, issued.Token))(t)
	return models.Requester{
		SessionID: identity.SessionID, PartnerUserID: identity.PartnerUserID, PublisherID: identity.PublisherID,
		AppID: identity.AppID, Environment: identity.Environment, SDKVersion: "1.4.0", Platform: "android",
	}
}

// events starts from roomy test settings, so limits stay out of the way
// unless a test tightens them.
func (f fixture) events(change func(*models.Settings)) *services.Events {
	settings := models.Settings{
		MaxBatchEvents: 100, MaxPropertiesBytes: 2048, MaxPropertyKeys: 20, MaxPropertyStringLength: 256,
		RateWindow: time.Minute, SessionLimit: 1000, DayLocation: time.UTC, MaxSummaryDays: 31, IntegrationRecentWindow: time.Hour,
		EarningsLedger:  models.EarningsLedger{EngagementKeyPrefix: "engagement:", PayableAccountType: "publisher_payable"},
		PageSizeDefault: 20, PageSizeMax: 100,
	}
	if change != nil {
		change(&settings)
	}
	return services.NewEvents(f.pool, app.EventsDeliveries{Decisioning: f.decisioning}, poolEngagements{f.pool}, settings)
}

// mustDeliveryToken funds and approves a campaign and returns the signed
// deliveryId decisioning offers r for it.
func (f fixture) mustDeliveryToken(t *testing.T, r models.Requester) string {
	t.Helper()
	ctx := context.Background()
	created := must(f.campaigns.CreateCampaign(ctx, campaignmodels.NewCampaign{
		BrandID: f.brandID, Name: "Mango Fizz launch", GigType: campaignmodels.GigTypeVideoPoll,
		PricePaise: 1000, RewardCredits: 4, StartsAt: time.Now().Add(-time.Hour), PlacementIDs: []string{f.placementID},
		Creative: campaignmodels.VideoCreative{
			DurationMs: 15500, ThumbnailURL: "https://cdn.example.com/thumb.jpg",
			Renditions: []campaignmodels.VideoRendition{{HeightPx: 480, URL: "https://cdn.example.com/480.mp4"}},
		},
		Poll: campaignmodels.PollInput{Question: "Which flavour next?", OptionLabels: []string{"Mango", "Lime"}},
	}))(t)
	must(f.campaigns.FundCampaign(ctx, created.ID, 100_000, "fund"))(t)
	must(f.campaigns.ChangeCampaignStatus(ctx, created.ID, campaignmodels.ActionApprove))(t)
	decision := must(f.decisioning.Decide(ctx, decisioningmodels.Requester{
		SessionID: r.SessionID, PartnerUserID: r.PartnerUserID, PublisherID: r.PublisherID, AppID: r.AppID, Environment: r.Environment,
	}, decisioningmodels.AdRequest{PlacementID: f.placementID}))(t)
	if len(decision.Gigs) != 1 {
		t.Fatalf("decision offered %d gigs, want 1", len(decision.Gigs))
	}
	return decision.Gigs[0].DeliveryToken
}

func (f fixture) countEvents(t *testing.T, sessionID string) int {
	t.Helper()
	var n int
	if err := f.pool.QueryRow(context.Background(), `SELECT count(*) FROM sdk_events WHERE session_id = $1`, sessionID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func sequence(n int64) *int64 { return &n }

func event(seq int64, name string) models.Event {
	return models.Event{EventID: "e-" + name, Sequence: sequence(seq), Name: name, OccurredAt: time.Now().Add(-time.Minute)}
}
