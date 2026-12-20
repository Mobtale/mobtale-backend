package services_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/services"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	"github.com/Mobtale/mobtale-backend/internal/platform/db"
	tenancymodels "github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	tenancyservices "github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

const (
	testDatabaseURLEnv   = "MOBTALE_TEST_DATABASE_URL"
	testCreditValuePaise = 100
	testPricePaise       = 1000
	testPageSizeDefault  = 2
	testPageSizeMax      = 3
)

type fixture struct {
	pool        *pgxpool.Pool
	ledger      *ledgerservices.Ledger
	tenancy     *tenancyservices.Tenancy
	campaigns   *services.Campaigns
	held        *heldBudget
	brandID     string
	placementID string
	appID       string
}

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
	brand, err := tenancy.CreateBrand(ctx, "Campaign Test Brand")
	if err != nil {
		t.Fatal(err)
	}
	publisher, err := tenancy.CreatePublisher(ctx, "Campaign Test Publisher")
	if err != nil {
		t.Fatal(err)
	}
	app, err := tenancy.CreateApp(ctx, publisher.ID, "Campaign Test App", tenancymodels.PlatformAndroid)
	if err != nil {
		t.Fatal(err)
	}
	placement, err := tenancy.CreatePlacement(ctx, app.ID, "Earn tab", []string{"video_poll"})
	if err != nil {
		t.Fatal(err)
	}
	ledger := ledgerservices.NewLedger(pool)
	held := &heldBudget{brandID: brand.ID}
	campaigns := services.NewCampaigns(pool, ledger, tenancy, nil, held, models.Settings{
		CreditValuePaise: testCreditValuePaise,
		DayLocation:      time.UTC,
		PageSizeDefault:  testPageSizeDefault,
		PageSizeMax:      testPageSizeMax,
	})
	return fixture{pool: pool, ledger: ledger, tenancy: tenancy, campaigns: campaigns, held: held, brandID: brand.ID, placementID: placement.ID, appID: app.ID}
}

func (f fixture) validInput() models.NewCampaign {
	return models.NewCampaign{
		BrandID:       f.brandID,
		Name:          "Mango Fizz launch",
		GigType:       models.GigTypeVideoPoll,
		PricePaise:    testPricePaise,
		RewardCredits: 4,
		StartsAt:      time.Now().Add(-time.Hour),
		PlacementIDs:  []string{f.placementID, f.placementID},
		Creative: models.VideoCreative{
			DurationMs:   15000,
			ThumbnailURL: "https://cdn.example.com/thumb.jpg",
			Renditions:   []models.VideoRendition{{HeightPx: 480, URL: "https://cdn.example.com/480.mp4"}},
		},
		Poll: models.PollInput{Question: "Which flavour next?", OptionLabels: []string{"Mango", "Lime"}},
	}
}

func (f fixture) mustCreate(t *testing.T) models.Campaign {
	t.Helper()
	campaign, err := f.campaigns.CreateCampaign(context.Background(), f.validInput())
	if err != nil {
		t.Fatal(err)
	}
	return campaign
}

func (f fixture) mustFund(t *testing.T, campaignID string, amountPaise int64, key string) models.Campaign {
	t.Helper()
	campaign, err := f.campaigns.FundCampaign(context.Background(), campaignID, amountPaise, key)
	if err != nil {
		t.Fatal(err)
	}
	return campaign
}

func (f fixture) brandCashBalance(t *testing.T) int64 {
	t.Helper()
	var balance int64
	err := f.pool.QueryRow(context.Background(),
		`SELECT balance FROM ledger_accounts WHERE type = 'brand_cash' AND owner_ref = $1`, f.brandID).Scan(&balance)
	if err != nil {
		t.Fatal(err)
	}
	return balance
}

// spendBudget moves money out of a campaign budget through the ledger, as a
// verified engagement will once that exists.
func (f fixture) spendBudget(t *testing.T, budgetAccountID, amountPaise int64) {
	t.Helper()
	f.spendBudgetWithKey(t, budgetAccountID, amountPaise, rules.NewID("test_spend_"))
}

func (f fixture) spendBudgetWithKey(t *testing.T, budgetAccountID, amountPaise int64, key string) {
	t.Helper()
	ctx := context.Background()
	revenue, err := f.ledger.EnsureAccount(ctx, ledgermodels.AccountMobtaleRevenue, "campaigns-test", "", false)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.ledger.Post(ctx, ledgermodels.PostRequest{
		Kind:           "test_spend",
		IdempotencyKey: key,
		Entries:        []ledgermodels.Entry{{AccountID: budgetAccountID, Amount: -amountPaise}, {AccountID: revenue.ID, Amount: amountPaise}},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func (f fixture) ledgerTransactions(t *testing.T, campaignID, kind string) int {
	t.Helper()
	var n int
	err := f.pool.QueryRow(context.Background(),
		`SELECT count(*) FROM ledger_transactions WHERE kind = $1 AND metadata->>'campaign_id' = $2`, kind, campaignID).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// recordingNotifier keeps every stop it is told about.
type recordingNotifier struct {
	stops []models.StoppedCampaign
	fail  error
}

func (n *recordingNotifier) CampaignStopped(_ context.Context, _ pgx.Tx, s models.StoppedCampaign) error {
	if n.fail != nil {
		return n.fail
	}
	n.stops = append(n.stops, s)
	return nil
}

// withNotifier is the fixture's campaigns, telling n about every stop.
func (f fixture) withNotifier(n models.StopNotifier) *services.Campaigns {
	return services.NewCampaigns(f.pool, f.ledger, f.tenancy, n, f.held, models.Settings{
		CreditValuePaise: testCreditValuePaise,
		DayLocation:      time.UTC,
		PageSizeDefault:  testPageSizeDefault,
		PageSizeMax:      testPageSizeMax,
	})
}

// publisherID is the publisher of the fixture's app.
func (f fixture) publisherID(t *testing.T) string {
	t.Helper()
	var id string
	if err := f.pool.QueryRow(context.Background(), `SELECT publisher_id FROM apps WHERE id = $1`, f.appID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}
