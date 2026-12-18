package services_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	"github.com/Mobtale/mobtale-backend/internal/platform/db"
	"github.com/Mobtale/mobtale-backend/internal/session/models"
	tenancymodels "github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	tenancyservices "github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

const testDatabaseURLEnv = "MOBTALE_TEST_DATABASE_URL"

func newTestPool(t *testing.T) *pgxpool.Pool {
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
	return pool
}

// mustPartner creates a fresh publisher, app and API secret, and returns the
// partner as tenancy authenticates it, plus the secret's credential id.
func mustPartner(t *testing.T, pool *pgxpool.Pool, environment string) models.Partner {
	t.Helper()
	ctx := context.Background()
	tenancy := tenancyservices.NewTenancy(pool, tenancymodels.Settings{PageSizeDefault: 20, PageSizeMax: 100})
	publisher, err := tenancy.CreatePublisher(ctx, "Session Test Publisher")
	if err != nil {
		t.Fatal(err)
	}
	app, err := tenancy.CreateApp(ctx, publisher.ID, "Session Test App", tenancymodels.PlatformAndroid)
	if err != nil {
		t.Fatal(err)
	}
	issued, err := tenancy.IssueAPICredential(ctx, app.ID, environment)
	if err != nil {
		t.Fatal(err)
	}
	return models.Partner{PublisherID: publisher.ID, AppID: app.ID, CredentialID: issued.Credential.ID, Environment: environment}
}

func revoke(t *testing.T, pool *pgxpool.Pool, credentialID string) {
	t.Helper()
	if _, err := tenancyservices.NewTenancy(pool, tenancymodels.Settings{PageSizeDefault: 20, PageSizeMax: 100}).RevokeAPICredential(context.Background(), credentialID); err != nil {
		t.Fatal(err)
	}
}
