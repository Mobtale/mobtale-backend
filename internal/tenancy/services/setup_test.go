package services_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	"github.com/Mobtale/mobtale-backend/internal/platform/db"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

const testDatabaseURLEnv = "MOBTALE_TEST_DATABASE_URL"

// Every test creates its own rows with fresh random ids, so tests never truncate.
func newTestTenancy(t *testing.T) (*services.Tenancy, *pgxpool.Pool) {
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
	return services.NewTenancy(pool, models.Settings{PageSizeDefault: 20, PageSizeMax: 100}), pool
}

func mustApp(t *testing.T, tenancy *services.Tenancy) models.App {
	t.Helper()
	ctx := context.Background()
	publisher, err := tenancy.CreatePublisher(ctx, "Test Publisher")
	if err != nil {
		t.Fatal(err)
	}
	app, err := tenancy.CreateApp(ctx, publisher.ID, "Test App", models.PlatformAndroid)
	if err != nil {
		t.Fatal(err)
	}
	return app
}
