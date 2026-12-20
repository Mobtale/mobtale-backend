package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

func TestGetPlacement(t *testing.T) {
	tenancy, _ := newTestTenancy(t)
	ctx := context.Background()
	app := mustApp(t, tenancy)
	created, err := tenancy.CreatePlacement(ctx, app.ID, "Earn tab", []string{"video_poll"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := tenancy.GetPlacement(ctx, created.ID)
	if err != nil || got.AppID != app.ID || len(got.GigTypes) != 1 || got.GigTypes[0] != "video_poll" {
		t.Fatalf("got %+v, %v", got, err)
	}
	if _, err := tenancy.GetPlacement(ctx, "plc_missing"); !errors.Is(err, models.ErrPlacementNotFound) {
		t.Fatalf("unknown placement: %v", err)
	}
}

func TestBrandNamesLeavesOutUnknownIDs(t *testing.T) {
	tenancy, _ := newTestTenancy(t)
	ctx := context.Background()
	brand, err := tenancy.CreateBrand(ctx, "Mango Fizz")
	if err != nil {
		t.Fatal(err)
	}
	names, err := tenancy.BrandNames(ctx, []string{brand.ID, "brd_missing"})
	if err != nil || len(names) != 1 || names[brand.ID] != "Mango Fizz" {
		t.Fatalf("got %v, %v", names, err)
	}
}

func TestAppPlacementsListsOnlyThatAppOldestFirst(t *testing.T) {
	tenancy, _ := newTestTenancy(t)
	ctx := context.Background()
	app := mustApp(t, tenancy)
	other := mustApp(t, tenancy)
	first, err := tenancy.CreatePlacement(ctx, app.ID, "Earn tab", []string{"video_poll"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := tenancy.CreatePlacement(ctx, app.ID, "Checkout", []string{"video_poll"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tenancy.CreatePlacement(ctx, other.ID, "Elsewhere", []string{"video_poll"}); err != nil {
		t.Fatal(err)
	}
	got, err := tenancy.AppPlacements(ctx, app.ID)
	if err != nil || len(got) != 2 || got[0].ID != first.ID || got[1].ID != second.ID || got[1].Name != "Checkout" {
		t.Fatalf("got %+v, %v; want Earn tab then Checkout", got, err)
	}
	none, err := tenancy.AppPlacements(ctx, "app_missing")
	if err != nil || none == nil || len(none) != 0 {
		t.Fatalf("unknown app: %v, %v; want an empty list", none, err)
	}
}

func TestGetBrandPublisherAndApp(t *testing.T) {
	tenancy, _ := newTestTenancy(t)
	ctx := context.Background()
	brand, err := tenancy.CreateBrand(ctx, "Mango Fizz")
	if err != nil {
		t.Fatal(err)
	}
	app := mustApp(t, tenancy)

	gotBrand, err := tenancy.GetBrand(ctx, brand.ID)
	if err != nil || gotBrand.Name != "Mango Fizz" {
		t.Fatalf("brand: %+v, %v", gotBrand, err)
	}
	gotApp, err := tenancy.GetApp(ctx, app.ID)
	if err != nil || gotApp.Name != "Test App" || gotApp.PublisherID != app.PublisherID || gotApp.Platform != models.PlatformAndroid {
		t.Fatalf("app: %+v, %v", gotApp, err)
	}
	gotPublisher, err := tenancy.GetPublisher(ctx, app.PublisherID)
	if err != nil || gotPublisher.Name != "Test Publisher" {
		t.Fatalf("publisher: %+v, %v", gotPublisher, err)
	}

	if _, err := tenancy.GetBrand(ctx, "brd_missing"); !errors.Is(err, models.ErrBrandNotFound) {
		t.Fatalf("unknown brand: %v", err)
	}
	if _, err := tenancy.GetPublisher(ctx, "pub_missing"); !errors.Is(err, models.ErrPublisherNotFound) {
		t.Fatalf("unknown publisher: %v", err)
	}
	if _, err := tenancy.GetApp(ctx, "app_missing"); !errors.Is(err, models.ErrAppNotFound) {
		t.Fatalf("unknown app: %v", err)
	}
}
