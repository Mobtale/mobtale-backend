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
	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/services"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	"github.com/Mobtale/mobtale-backend/internal/platform/db"
	sessionmodels "github.com/Mobtale/mobtale-backend/internal/session/models"
	sessionservices "github.com/Mobtale/mobtale-backend/internal/session/services"
	tenancymodels "github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	tenancyservices "github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

const (
	testDatabaseURLEnv = "MOBTALE_TEST_DATABASE_URL"
	testPricePaise     = 1000
	testRetryAfter     = 30 * time.Minute
	testDeliveryTTL    = 20 * time.Minute
)

var testSigningKey = []byte("decisioning-test-key-0123456789abcdef")

type fixture struct {
	pool        *pgxpool.Pool
	ledger      *ledgerservices.Ledger
	tenancy     *tenancyservices.Tenancy
	campaigns   *campaignservices.Campaigns
	sessions    *sessionservices.Sessions
	brandID     string
	appID       string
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

	ledger := ledgerservices.NewLedger(pool)
	campaigns := campaignservices.NewCampaigns(pool, ledger, tenancy, nil, app.CampaignHeldBudget{}, campaignmodels.Settings{
		CreditValuePaise: 100, DayLocation: time.UTC, PageSizeDefault: 20, PageSizeMax: 100,
	})
	sessions := sessionservices.NewSessions(pool, sessionmodels.Settings{TTL: time.Hour, RateWindow: time.Minute, PerAppLimit: 1000, PerUserLimit: 1000})
	partner := sessionmodels.Partner{PublisherID: publisher.ID, AppID: application.ID, CredentialID: credential.Credential.ID, Environment: tenancymodels.EnvironmentLive}
	f := fixture{
		pool: pool, ledger: ledger, tenancy: tenancy, campaigns: campaigns, sessions: sessions,
		brandID: brand.ID, appID: application.ID, placementID: placement.ID, partner: partner,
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
		AppID: identity.AppID, Environment: identity.Environment,
	}
}

func (f fixture) decisioning(maxGigs int, slackBasisPoints int64) *services.Decisioning {
	return f.decisioningWith(func(s *models.Settings) {
		s.MaxGigs, s.PacingSlackBasisPoints = maxGigs, slackBasisPoints
	})
}

// decisioningWith starts from roomy test settings, so caps and the rate
// limit stay out of the way unless a test tightens them.
func (f fixture) decisioningWith(change func(*models.Settings)) *services.Decisioning {
	settings := models.Settings{
		MaxGigs: 3, DeliveryTTL: testDeliveryTTL, EmptyRetryAfter: testRetryAfter, DayLocation: time.UTC,
		SigningKey: testSigningKey, UserDailyCompletionCap: 100, UserCampaignDailyCompletionCap: 100,
		RateWindow: time.Minute, RequestLimit: 1000,
	}
	change(&settings)
	return f.decisioningControlled(fixedControl{}, settings)
}

func (f fixture) decisioningControlled(control models.DeliveryControl, settings models.Settings) *services.Decisioning {
	placements := app.DecisioningPlacements{Tenancy: f.tenancy}
	return services.NewDecisioning(f.pool, app.DecisioningCampaigns{Campaigns: f.campaigns}, placements, placements, control, settings)
}

// fixedControl stands in for the emergency stop, so these tests never depend
// on a stop another package's test left behind.
type fixedControl struct {
	stopped bool
	err     error
}

func (c fixedControl) DeliveryStopped(context.Context) (bool, error) { return c.stopped, c.err }

// mustSandboxRequester opens a sandbox SDK session in the fixture's app.
func (f fixture) mustSandboxRequester(t *testing.T, partnerUserRef string) models.Requester {
	t.Helper()
	credential := must(f.tenancy.IssueAPICredential(context.Background(), f.appID, tenancymodels.EnvironmentSandbox))(t)
	sandbox := f
	sandbox.partner.CredentialID, sandbox.partner.Environment = credential.Credential.ID, tenancymodels.EnvironmentSandbox
	return sandbox.mustRequester(t, partnerUserRef)
}

// complete marks the decision's deliveries completed now, as verification
// will.
func (f fixture) complete(t *testing.T, decisionID string) {
	t.Helper()
	if _, err := f.pool.Exec(context.Background(), `UPDATE deliveries SET completed_at = now() WHERE decision_id = $1`, decisionID); err != nil {
		t.Fatal(err)
	}
}

// expire moves the decision's deliveries' expiry into the past.
func (f fixture) expire(t *testing.T, decisionID string) {
	t.Helper()
	if _, err := f.pool.Exec(context.Background(), `UPDATE deliveries SET expires_at = now() - interval '1 second' WHERE decision_id = $1`, decisionID); err != nil {
		t.Fatal(err)
	}
}

type campaignTerms struct {
	pricePaise       int64
	rewardCredits    int64
	dailyBudgetPaise *int64
	placementID      string
	// fundPaise defaults to 100 engagements.
	fundPaise int64
}

// mustServingCampaign creates, funds and approves a campaign on the
// fixture's placement unless terms name another.
func (f fixture) mustServingCampaign(t *testing.T, terms campaignTerms) campaignmodels.Campaign {
	t.Helper()
	ctx := context.Background()
	if terms.pricePaise == 0 {
		terms.pricePaise = testPricePaise
	}
	if terms.rewardCredits == 0 {
		terms.rewardCredits = 4
	}
	if terms.placementID == "" {
		terms.placementID = f.placementID
	}
	created := must(f.campaigns.CreateCampaign(ctx, campaignmodels.NewCampaign{
		BrandID: f.brandID, Name: "Mango Fizz launch", GigType: campaignmodels.GigTypeVideoPoll,
		PricePaise: terms.pricePaise, RewardCredits: terms.rewardCredits, DailyBudgetPaise: terms.dailyBudgetPaise,
		StartsAt: time.Now().Add(-time.Hour), PlacementIDs: []string{terms.placementID},
		Creative: campaignmodels.VideoCreative{
			DurationMs: 15500, ThumbnailURL: "https://cdn.example.com/thumb.jpg",
			Renditions: []campaignmodels.VideoRendition{{HeightPx: 480, URL: "https://cdn.example.com/480.mp4"}},
		},
		Poll: campaignmodels.PollInput{Question: "Which flavour next?", OptionLabels: []string{"Mango", "Lime"}},
	}))(t)
	if terms.fundPaise == 0 {
		terms.fundPaise = 100 * terms.pricePaise
	}
	must(f.campaigns.FundCampaign(ctx, created.ID, terms.fundPaise, "fund"))(t)
	return must(f.campaigns.ChangeCampaignStatus(ctx, created.ID, campaignmodels.ActionApprove))(t)
}

// spend moves money out of a campaign budget the way a verified engagement
// will once verification exists.
func (f fixture) spend(t *testing.T, budgetAccountID, amountPaise int64) {
	t.Helper()
	ctx := context.Background()
	revenue := must(f.ledger.EnsureAccount(ctx, ledgermodels.AccountMobtaleRevenue, "decisioning-test", "", false))(t)
	must(f.ledger.Post(ctx, ledgermodels.PostRequest{
		IdempotencyKey: rules.NewID("test_spend_"),
		Kind:           "test_spend",
		Entries: []ledgermodels.Entry{
			{AccountID: budgetAccountID, Amount: -amountPaise},
			{AccountID: revenue.ID, Amount: amountPaise},
		},
	}))(t)
}

func paise(v int64) *int64 { return &v }

func intPtr(v int) *int { return &v }
