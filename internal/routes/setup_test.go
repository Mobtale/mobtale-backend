package routes_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/legacy"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/api"
	"github.com/Mobtale/mobtale-backend/internal/app"
	campaignmodels "github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	campaignservices "github.com/Mobtale/mobtale-backend/internal/campaigns/services"
	eventservices "github.com/Mobtale/mobtale-backend/internal/events/services"
	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	"github.com/Mobtale/mobtale-backend/internal/platform/db"
	"github.com/Mobtale/mobtale-backend/internal/platform/sdkclient"
	"github.com/Mobtale/mobtale-backend/internal/routes"
	sessionmodels "github.com/Mobtale/mobtale-backend/internal/session/models"
	sessionservices "github.com/Mobtale/mobtale-backend/internal/session/services"
	tenancymodels "github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	tenancyservices "github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

const (
	testDatabaseURLEnv   = "MOBTALE_TEST_DATABASE_URL"
	testAdminToken       = "test-admin-token"
	testMaxBodyBytes     = 1 << 16
	testSessionTTL       = 15 * time.Minute
	testCreditValuePaise = 100
	testPageSizeDefault  = 20
	testPageSizeMax      = 100
	testSigningKey       = "routes-test-delivery-signing-key-0123456789"
)

type testServer struct {
	t       *testing.T
	handler http.Handler
	router  routers.Router
	// events lets a test run the worker's rollup the way the worker would.
	events *eventservices.Events
	// pool lets a test look at what the API wrote, such as the webhook outbox.
	pool *pgxpool.Pool
}

type testResponse struct {
	Status int
	Header http.Header
	Body   map[string]any
}

func newTestServer(t *testing.T, adminToken string) *testServer {
	t.Helper()
	return newTestServerWithSessions(t, adminToken, testSessions())
}

// testSessions are session settings loose enough that no test hits a limit.
func testSessions() sessionmodels.Settings {
	return sessionmodels.Settings{TTL: testSessionTTL, RateWindow: time.Minute, PerAppLimit: 1000, PerUserLimit: 1000}
}

func newTestServerWithSessions(t *testing.T, adminToken string, sessionSettings sessionmodels.Settings) *testServer {
	t.Helper()
	return newTestServerWithOptions(t, adminToken, sessionSettings, testSigningKey)
}

// An empty signingKey builds the API the way it starts without one: no ad requests.
func newTestServerWithOptions(t *testing.T, adminToken string, sessionSettings sessionmodels.Settings, signingKey string) *testServer {
	t.Helper()
	return buildTestServer(t, adminToken, sessionSettings, signingKey, 0, nil)
}

// newTestServerWithMinWatch makes completions wait for that share of the
// video (in basis points); the other servers accept them at once.
func newTestServerWithMinWatch(t *testing.T, minWatchBasisPoints int) *testServer {
	t.Helper()
	return buildTestServer(t, testAdminToken, testSessions(), testSigningKey, minWatchBasisPoints, nil)
}

// newTestServerWithWebhooks turns webhooks on; the other servers leave them
// off, so their tests write nothing to the outbox.
func newTestServerWithWebhooks(t *testing.T) *testServer {
	t.Helper()
	return buildTestServer(t, testAdminToken, testSessions(), testSigningKey, 0, &testWebhooks)
}

// newTestServerWithStrictWebhooks turns webhooks on with production's URL
// rules: https only, and no private or local addresses.
func newTestServerWithStrictWebhooks(t *testing.T) *testServer {
	t.Helper()
	strict := testWebhooks
	strict.AllowInsecureURLs = false
	strict.AllowPrivateAddresses = false
	return buildTestServer(t, testAdminToken, testSessions(), testSigningKey, 0, &strict)
}

// A nil webhookSettings leaves webhooks off.
func buildTestServer(t *testing.T, adminToken string, sessionSettings sessionmodels.Settings, signingKey string, minWatchBasisPoints int, webhookSettings *config.Webhooks) *testServer {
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
	webhookConfig := config.Config{}
	if webhookSettings != nil {
		webhookConfig.Webhooks = *webhookSettings
	}
	webhooks := app.NewWebhooks(pool, webhookConfig)
	campaigns := campaignservices.NewCampaigns(pool, ledgerservices.NewLedger(pool), tenancy, app.NewCampaignStopNotifier(pool, tenancy, webhookConfig), app.CampaignHeldBudget{}, campaignmodels.Settings{
		CreditValuePaise: testCreditValuePaise,
		DayLocation:      time.UTC,
		PageSizeDefault:  testPageSizeDefault,
		PageSizeMax:      testPageSizeMax,
	})
	decisioning := app.NewDecisioning(pool, tenancy, campaigns, config.Config{
		Campaigns: config.Campaigns{DayLocation: time.UTC},
		Decisioning: config.Decisioning{
			MaxGigs:                        3,
			DeliveryTTL:                    30 * time.Minute,
			EmptyRetryAfter:                30 * time.Minute,
			SigningKey:                     signingKey,
			UserDailyCompletionCap:         10,
			UserCampaignDailyCompletionCap: 1,
			RateWindow:                     time.Minute,
			RequestLimit:                   testAdRequestLimit,
		},
	})
	cfg := config.Config{
		Decisioning: config.Decisioning{SigningKey: signingKey},
		Credits: config.Credits{
			ValuePaise: testCreditValuePaise, Name: "Coins", PublisherShareBasisPoints: 5000,
			HistoryPageSizeDefault: testPageSizeDefault, HistoryPageSizeMax: testPageSizeMax,
		},
		Verification: config.Verification{StartTokenTTL: 24 * time.Hour, MinWatchBasisPoints: minWatchBasisPoints},
	}
	sessions := sessionservices.NewSessions(pool, sessionSettings)
	cfg.Redemption = config.Redemption{TTL: testRedemptionTTL}
	notices := app.NewWebhookNotices(webhooks, sessions)
	credits, redemptions := app.NewWallet(pool, sessions, notices, cfg)
	verification := app.NewVerification(pool, decisioning, campaigns, tenancy, credits, app.NewCreditReversals(pool, credits, redemptions), notices, cfg)
	events := app.NewEvents(pool, decisioning, verification, config.Config{
		Campaigns: config.Campaigns{DayLocation: time.UTC},
		Events: config.Events{
			MaxBatchEvents: 100, MaxPropertiesBytes: 2048, MaxPropertyKeys: 20, MaxPropertyStringLength: 256,
			RateWindow: time.Minute, SessionLimit: testEventLimit, MaxSummaryDays: testSummaryMaxDays, IntegrationRecentWindow: time.Hour,
		},
		Admin: config.Admin{PageSizeDefault: testPageSizeDefault, PageSizeMax: testPageSizeMax},
	})
	handler := routes.Build(slog.New(slog.NewTextHandler(io.Discard, nil)), routes.Dependencies{
		Pool:             pool,
		ReadinessTimeout: time.Second,
		MaxBodyBytes:     testMaxBodyBytes,
		AdminToken:       adminToken,
		Admin: app.NewAdmin(pool, config.Admin{
			Token: adminToken, PageSizeDefault: testPageSizeDefault, PageSizeMax: testPageSizeMax,
			SessionTTL: time.Hour, InviteTTL: time.Hour, SignInMaxFailures: 5, SignInLockout: time.Minute,
		}),
		Tenancy:        tenancy,
		Sessions:       sessions,
		Campaigns:      campaigns,
		Decisioning:    decisioning,
		Verification:   verification,
		Credits:        credits,
		Redemptions:    redemptions,
		Events:         events,
		PartnerConfigs: app.NewPartnerConfigs(pool, tenancy, partnerConfigTestConfig(cfg, webhookConfig.Webhooks)),
		Payouts:        app.NewPayouts(pool, config.Admin{PageSizeDefault: 20, PageSizeMax: 100}),
		Notices:        app.NewNotices(pool, config.Admin{PageSizeDefault: 20, PageSizeMax: 100}),
		Support:        app.NewSupport(pool, config.Admin{PageSizeDefault: 20, PageSizeMax: 100}),
		PayoutProfiles: app.NewPayoutProfiles(pool, config.Config{
			Admin:          config.Admin{PageSizeDefault: 20, PageSizeMax: 100},
			PayoutProfiles: config.PayoutProfiles{Key: []byte("routes-test-payout-key-32-bytes!"), KeyVersion: 1},
		}),
		MinSDKVersion: testMinSDKVersion,
		Webhooks:      webhooks,
	})
	return &testServer{t: t, handler: handler, router: contractRouter(t), events: events, pool: pool}
}

// testMinSDKVersion is the oldest SDK the routes accept; sdkHeaders send 1.0.0.
var testMinSDKVersion = sdkclient.Version{Major: 1}

// testRedemptionTTL is how long reserved credits stay held.
const testRedemptionTTL = 15 * time.Minute

// testAdRequestLimit is how many ad requests one user may make a minute.
const testAdRequestLimit = 3

// testEventLimit is how many events one SDK session may send a minute.
const testEventLimit = 5

// testSummaryMaxDays is the longest range one event summaries request may cover.
const testSummaryMaxDays = 31

func contractRouter(t *testing.T) routers.Router {
	t.Helper()
	spec, err := openapi3.NewLoader().LoadFromData(api.OpenAPISpec())
	if err != nil {
		t.Fatal(err)
	}
	spec.Servers = nil
	router, err := legacy.NewRouter(spec)
	if err != nil {
		t.Fatal(err)
	}
	return router
}

// Sends a request through the real routes and checks the response against api/openapi.yaml.
func (s *testServer) do(method, path, bearer, rawBody string) testResponse {
	s.t.Helper()
	return s.doWithHeaders(method, path, bearer, rawBody, nil)
}

func (s *testServer) doWithHeaders(method, path, bearer, rawBody string, headers map[string]string) testResponse {
	s.t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(rawBody))
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	if rawBody != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	rec := httptest.NewRecorder()
	s.handler.ServeHTTP(rec, req)

	s.checkAgainstContract(req, rec)

	var body map[string]any
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			s.t.Fatalf("%s %s: response is not JSON: %q", method, path, rec.Body.String())
		}
	}
	return testResponse{Status: rec.Code, Header: rec.Header(), Body: body}
}

func (s *testServer) checkAgainstContract(req *http.Request, rec *httptest.ResponseRecorder) {
	s.t.Helper()
	route, pathParams, err := s.router.FindRoute(req)
	if err != nil {
		s.t.Fatalf("%s %s is not in the contract: %v", req.Method, req.URL.Path, err)
	}
	input := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: &openapi3filter.RequestValidationInput{
			Request:    req,
			PathParams: pathParams,
			Route:      route,
		},
		Status:  rec.Code,
		Header:  rec.Header(),
		Body:    io.NopCloser(bytes.NewReader(rec.Body.Bytes())),
		Options: &openapi3filter.Options{IncludeResponseStatus: true},
	}
	if err := openapi3filter.ValidateResponse(context.Background(), input); err != nil {
		s.t.Fatalf("%s %s returned %d, which breaks the contract: %v\nbody: %s", req.Method, req.URL.Path, rec.Code, err, rec.Body.String())
	}
}

func (s *testServer) mustCreate(path, rawBody, idField string) string {
	s.t.Helper()
	res := s.do(http.MethodPost, path, testAdminToken, rawBody)
	if res.Status != http.StatusCreated {
		s.t.Fatalf("POST %s: status %d, body %v", path, res.Status, res.Body)
	}
	id, _ := res.Body[idField].(string)
	if id == "" {
		s.t.Fatalf("POST %s: no %s in %v", path, idField, res.Body)
	}
	return id
}

func wantError(t *testing.T, res testResponse, status int, code string) {
	t.Helper()
	if res.Status != status || res.Body["code"] != code {
		t.Fatalf("got %d %v, want %d %s", res.Status, res.Body, status, code)
	}
}

// mustSecret sets up a publisher and app through the admin routes and
// returns a fresh API secret for them, with its credential id.
func (s *testServer) mustSecret(environment string) (secret, credentialID string) {
	s.t.Helper()
	publisherID := s.mustCreate("/v1/admin/publishers", `{"name":"Shoply"}`, "publisherId")
	appID := s.mustCreate("/v1/admin/publishers/"+publisherID+"/apps", `{"name":"Shoply Android","platform":"android"}`, "appId")
	issued := s.do(http.MethodPost, "/v1/admin/apps/"+appID+"/api-credentials", testAdminToken, `{"environment":"`+environment+`"}`)
	if issued.Status != http.StatusCreated {
		s.t.Fatalf("issue secret: %d %v", issued.Status, issued.Body)
	}
	return issued.Body["secret"].(string), issued.Body["credentialId"].(string)
}

// doRaw skips the contract check, for routes that are deliberately not served.
func (s *testServer) doRaw(method, path, rawBody string) *httptest.ResponseRecorder {
	s.t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(rawBody))
	rec := httptest.NewRecorder()
	s.handler.ServeHTTP(rec, req)
	return rec
}
