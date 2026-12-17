package services_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

func TestCreateBrandPublisherAppPlacement(t *testing.T) {
	tenancy, _ := newTestTenancy(t)
	ctx := context.Background()

	brand, err := tenancy.CreateBrand(ctx, "  Acme Foods ")
	if err != nil || !strings.HasPrefix(brand.ID, models.IDPrefixBrand) || brand.Name != "Acme Foods" || brand.CreatedAt.IsZero() {
		t.Fatalf("brand = %+v, %v", brand, err)
	}

	publisher, err := tenancy.CreatePublisher(ctx, "Shoply")
	if err != nil || !strings.HasPrefix(publisher.ID, models.IDPrefixPublisher) {
		t.Fatalf("publisher = %+v, %v", publisher, err)
	}

	app, err := tenancy.CreateApp(ctx, publisher.ID, "Shoply Android", models.PlatformAndroid)
	if err != nil || app.PublisherID != publisher.ID || !strings.HasPrefix(app.ID, models.IDPrefixApp) {
		t.Fatalf("app = %+v, %v", app, err)
	}

	placement, err := tenancy.CreatePlacement(ctx, app.ID, "Earn tab", []string{models.GigTypeVideoPoll, models.GigTypeVideoPoll})
	if err != nil || placement.AppID != app.ID || !slices.Equal(placement.GigTypes, []string{models.GigTypeVideoPoll}) {
		t.Fatalf("placement = %+v, %v", placement, err)
	}
}

func TestCreateRejectsUnknownParents(t *testing.T) {
	tenancy, _ := newTestTenancy(t)
	ctx := context.Background()

	if _, err := tenancy.CreateApp(ctx, "pub_missing", "App", models.PlatformIOS); !errors.Is(err, models.ErrPublisherNotFound) {
		t.Errorf("app under missing publisher: %v", err)
	}
	if _, err := tenancy.CreatePlacement(ctx, "app_missing", "Earn", []string{models.GigTypeVideoPoll}); !errors.Is(err, models.ErrAppNotFound) {
		t.Errorf("placement under missing app: %v", err)
	}
	if _, err := tenancy.IssueAPICredential(ctx, "app_missing", models.EnvironmentLive); !errors.Is(err, models.ErrAppNotFound) {
		t.Errorf("credential under missing app: %v", err)
	}
}

func TestCreateRejectsInvalidInputAndWritesNothing(t *testing.T) {
	tenancy, pool := newTestTenancy(t)
	ctx := context.Background()
	app := mustApp(t, tenancy)

	var placementsBefore, credentialsBefore int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM placements WHERE app_id = $1`, app.ID).Scan(&placementsBefore)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM api_credentials WHERE app_id = $1`, app.ID).Scan(&credentialsBefore)

	cases := []struct {
		name string
		run  func() error
		want error
	}{
		{"blank brand", func() error { _, err := tenancy.CreateBrand(ctx, " "); return err }, models.ErrInvalidName},
		{"unknown platform", func() error { _, err := tenancy.CreateApp(ctx, app.PublisherID, "X", "windows"); return err }, models.ErrInvalidPlatform},
		{"no gig types", func() error { _, err := tenancy.CreatePlacement(ctx, app.ID, "Earn", nil); return err }, models.ErrInvalidGigTypes},
		{"unknown environment", func() error { _, err := tenancy.IssueAPICredential(ctx, app.ID, "prod"); return err }, models.ErrInvalidEnvironment},
	}
	for _, c := range cases {
		if err := c.run(); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, err, c.want)
		}
	}

	var placementsAfter, credentialsAfter int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM placements WHERE app_id = $1`, app.ID).Scan(&placementsAfter)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM api_credentials WHERE app_id = $1`, app.ID).Scan(&credentialsAfter)
	if placementsAfter != placementsBefore || credentialsAfter != credentialsBefore {
		t.Fatal("invalid input wrote rows")
	}
}
