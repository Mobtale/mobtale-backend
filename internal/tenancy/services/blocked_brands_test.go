package services_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

func TestBlockAndUnblockBrands(t *testing.T) {
	tenancy, _ := newTestTenancy(t)
	ctx := context.Background()
	publisher, err := tenancy.CreatePublisher(ctx, "Shoply")
	if err != nil {
		t.Fatal(err)
	}
	brand, err := tenancy.CreateBrand(ctx, "Mango Fizz")
	if err != nil {
		t.Fatal(err)
	}

	if ids, err := tenancy.BlockedBrandIDs(ctx, publisher.ID); err != nil || len(ids) != 0 {
		t.Fatalf("new publisher blocks %v, %v; want none", ids, err)
	}
	for range 2 {
		ids, err := tenancy.BlockBrand(ctx, publisher.ID, brand.ID)
		if err != nil || !slices.Equal(ids, []string{brand.ID}) {
			t.Fatalf("block twice: %v, %v", ids, err)
		}
	}
	for range 2 {
		ids, err := tenancy.UnblockBrand(ctx, publisher.ID, brand.ID)
		if err != nil || len(ids) != 0 {
			t.Fatalf("unblock twice: %v, %v", ids, err)
		}
	}

	if _, err := tenancy.BlockBrand(ctx, "pub_missing", brand.ID); !errors.Is(err, models.ErrPublisherNotFound) {
		t.Fatalf("unknown publisher: %v", err)
	}
	if _, err := tenancy.BlockBrand(ctx, publisher.ID, "brd_missing"); !errors.Is(err, models.ErrBrandNotFound) {
		t.Fatalf("unknown brand: %v", err)
	}
	if _, err := tenancy.UnblockBrand(ctx, "pub_missing", brand.ID); !errors.Is(err, models.ErrPublisherNotFound) {
		t.Fatalf("unblock for unknown publisher: %v", err)
	}
	if _, err := tenancy.BlockedBrandIDs(ctx, "pub_missing"); !errors.Is(err, models.ErrPublisherNotFound) {
		t.Fatalf("list for unknown publisher: %v", err)
	}
}
