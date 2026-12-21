package services_test

import (
	"context"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

func TestPublisherAppsWithPlacementsGroupsPlacementsUnderTheirOwnApp(t *testing.T) {
	tenancy, _ := newTestTenancy(t)
	ctx := context.Background()
	publisher, err := tenancy.CreatePublisher(ctx, "Grouped")
	if err != nil {
		t.Fatal(err)
	}
	android, err := tenancy.CreateApp(ctx, publisher.ID, "Android", models.PlatformAndroid)
	if err != nil {
		t.Fatal(err)
	}
	web, err := tenancy.CreateApp(ctx, publisher.ID, "Web", models.PlatformWeb)
	if err != nil {
		t.Fatal(err)
	}
	feed, err := tenancy.CreatePlacement(ctx, android.ID, "Feed", []string{"video_poll"})
	if err != nil {
		t.Fatal(err)
	}
	rewards, err := tenancy.CreatePlacement(ctx, android.ID, "Rewards", []string{"video_poll"})
	if err != nil {
		t.Fatal(err)
	}
	other := mustApp(t, tenancy)
	if _, err := tenancy.CreatePlacement(ctx, other.ID, "Someone else's", []string{"video_poll"}); err != nil {
		t.Fatal(err)
	}

	apps, err := tenancy.PublisherAppsWithPlacements(ctx, publisher.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(apps) != 2 || apps[0].App.ID != android.ID || apps[1].App.ID != web.ID {
		t.Fatalf("apps %+v", apps)
	}
	if got := apps[0].Placements; len(got) != 2 || got[0].ID != feed.ID || got[1].ID != rewards.ID {
		t.Fatalf("android placements %+v", got)
	}
	if got := apps[1].Placements; got == nil || len(got) != 0 {
		t.Fatalf("web placements %+v, want an empty list", got)
	}
	none, err := tenancy.PublisherAppsWithPlacements(ctx, "pub_missing")
	if err != nil || len(none) != 0 {
		t.Fatalf("unknown publisher: %+v, %v", none, err)
	}
}
