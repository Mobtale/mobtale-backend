package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

func TestListBrandsPagesThroughEveryBrandInIDOrder(t *testing.T) {
	tenancy, _ := newTestTenancy(t)
	ctx := context.Background()
	want := map[string]bool{}
	for _, name := range []string{"Brand One", "Brand Two", "Brand Three"} {
		b, err := tenancy.CreateBrand(ctx, name)
		if err != nil {
			t.Fatal(err)
		}
		want[b.ID] = true
	}
	seen, after := 0, ""
	for {
		page, err := tenancy.ListBrands(ctx, models.PageRequest{After: after, Limit: 2})
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Brands) > 2 {
			t.Fatalf("page of %d, want at most 2", len(page.Brands))
		}
		for _, b := range page.Brands {
			if b.ID <= after {
				t.Fatalf("%s came after %s", b.ID, after)
			}
			after = b.ID
			if want[b.ID] {
				seen++
			}
		}
		if page.NextAfter == "" {
			break
		}
		if page.NextAfter != after {
			t.Fatalf("nextAfter %s, last id %s", page.NextAfter, after)
		}
	}
	if seen != len(want) {
		t.Fatalf("saw %d of %d new brands", seen, len(want))
	}
}

func TestListPublishersPagesThroughEveryPublisher(t *testing.T) {
	tenancy, _ := newTestTenancy(t)
	ctx := context.Background()
	created, err := tenancy.CreatePublisher(ctx, "Listed Publisher")
	if err != nil {
		t.Fatal(err)
	}
	found, after := false, ""
	for {
		page, err := tenancy.ListPublishers(ctx, models.PageRequest{After: after, Limit: 1})
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range page.Publishers {
			found = found || (p.ID == created.ID && p.Name == "Listed Publisher")
		}
		if page.NextAfter == "" {
			break
		}
		after = page.NextAfter
	}
	if !found {
		t.Fatal("new publisher never listed")
	}
}

func TestListPublisherApps(t *testing.T) {
	tenancy, _ := newTestTenancy(t)
	ctx := context.Background()
	publisher, err := tenancy.CreatePublisher(ctx, "Two Apps")
	if err != nil {
		t.Fatal(err)
	}
	first, err := tenancy.CreateApp(ctx, publisher.ID, "Android", models.PlatformAndroid)
	if err != nil {
		t.Fatal(err)
	}
	second, err := tenancy.CreateApp(ctx, publisher.ID, "Web", models.PlatformWeb)
	if err != nil {
		t.Fatal(err)
	}
	apps, err := tenancy.ListPublisherApps(ctx, publisher.ID)
	if err != nil || len(apps) != 2 || apps[0].ID != first.ID || apps[1].ID != second.ID {
		t.Fatalf("got %+v, %v", apps, err)
	}
	if _, err := tenancy.ListPublisherApps(ctx, "pub_missing"); !errors.Is(err, models.ErrPublisherNotFound) {
		t.Fatalf("unknown publisher: %v", err)
	}
}

func TestListAppPlacements(t *testing.T) {
	tenancy, _ := newTestTenancy(t)
	ctx := context.Background()
	app := mustApp(t, tenancy)
	empty, err := tenancy.ListAppPlacements(ctx, app.ID)
	if err != nil || len(empty) != 0 {
		t.Fatalf("new app: %v, %v", empty, err)
	}
	placement, err := tenancy.CreatePlacement(ctx, app.ID, "Earn tab", []string{"video_poll"})
	if err != nil {
		t.Fatal(err)
	}
	placements, err := tenancy.ListAppPlacements(ctx, app.ID)
	if err != nil || len(placements) != 1 || placements[0].ID != placement.ID {
		t.Fatalf("got %+v, %v", placements, err)
	}
	if _, err := tenancy.ListAppPlacements(ctx, "app_missing"); !errors.Is(err, models.ErrAppNotFound) {
		t.Fatalf("unknown app: %v", err)
	}
}

func TestListAppCredentialsKeepsRevokedOnesAndNoSecrets(t *testing.T) {
	tenancy, _ := newTestTenancy(t)
	ctx := context.Background()
	app := mustApp(t, tenancy)
	issued, err := tenancy.IssueAPICredential(ctx, app.ID, models.EnvironmentSandbox)
	if err != nil {
		t.Fatal(err)
	}
	live := issued.Credential
	if _, err := tenancy.RevokeAPICredential(ctx, live.ID); err != nil {
		t.Fatal(err)
	}
	credentials, err := tenancy.ListAppCredentials(ctx, app.ID)
	if err != nil || len(credentials) != 1 || credentials[0].ID != live.ID || credentials[0].RevokedAt == nil ||
		credentials[0].SecretPrefix != live.SecretPrefix {
		t.Fatalf("got %+v, %v", credentials, err)
	}
	if _, err := tenancy.ListAppCredentials(ctx, "app_missing"); !errors.Is(err, models.ErrAppNotFound) {
		t.Fatalf("unknown app: %v", err)
	}
}
