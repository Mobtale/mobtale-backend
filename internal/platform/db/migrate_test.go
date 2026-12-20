package db_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	"github.com/Mobtale/mobtale-backend/internal/platform/db"
)

// The API and the worker both migrate when they start, so on a fresh
// database they race; every one of them must come up.
func TestMigrateFromManyProcessesAtOnceOnAFreshDatabase(t *testing.T) {
	url := os.Getenv("MOBTALE_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("MOBTALE_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	schema := fmt.Sprintf("migrate_race_%d", time.Now().UnixNano())
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE") })

	separator := "?"
	if strings.Contains(url, "?") {
		separator = "&"
	}
	const processes = 6
	pools := make([]*pgxpool.Pool, processes)
	for i := range pools {
		pool, err := db.Open(ctx, config.Database{URL: url + separator + "search_path=" + schema, MaxConns: 2, MaxConnIdleTime: time.Minute, PingTimeout: 5 * time.Second})
		if err != nil {
			t.Fatal(err)
		}
		defer pool.Close()
		pools[i] = pool
	}

	errs := make([]error, processes)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i, pool := range pools {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			errs[i] = db.Migrate(ctx, pool)
		}()
	}
	close(start)
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Errorf("process %d: %v", i, err)
		}
	}
}
