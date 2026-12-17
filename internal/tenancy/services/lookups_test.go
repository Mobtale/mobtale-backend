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
