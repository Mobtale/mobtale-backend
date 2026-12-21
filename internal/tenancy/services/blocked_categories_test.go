package services_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

func TestBlockingACategoryBlocksEveryBrandInIt(t *testing.T) {
	tenancy, _ := newTestTenancy(t)
	ctx := context.Background()
	publisher, err := tenancy.CreatePublisher(ctx, "Category blocker")
	if err != nil {
		t.Fatal(err)
	}
	betting, err := tenancy.CreateBrandInCategory(ctx, "BetFast", models.CategoryGaming)
	if err != nil {
		t.Fatal(err)
	}
	snacks, err := tenancy.CreateBrandInCategory(ctx, "Crunchy", models.CategoryFoodBeverages)
	if err != nil {
		t.Fatal(err)
	}
	if betting.Category != models.CategoryGaming {
		t.Fatalf("created brand %+v", betting)
	}

	blocked, err := tenancy.BlockCategory(ctx, publisher.ID, models.CategoryGaming)
	if err != nil || len(blocked) != 1 || blocked[0].Category != models.CategoryGaming {
		t.Fatalf("block: %+v, %v", blocked, err)
	}
	if again, err := tenancy.BlockCategory(ctx, publisher.ID, models.CategoryGaming); err != nil || len(again) != 1 {
		t.Fatalf("block twice: %+v, %v", again, err)
	}
	ids, err := tenancy.BlockedBrandIDs(ctx, publisher.ID)
	if err != nil || !slices.Contains(ids, betting.ID) || slices.Contains(ids, snacks.ID) {
		t.Fatalf("blocked brand ids %v, %v", ids, err)
	}

	if _, err := tenancy.SetBrandCategory(ctx, snacks.ID, models.CategoryGaming); err != nil {
		t.Fatal(err)
	}
	if ids, _ := tenancy.BlockedBrandIDs(ctx, publisher.ID); !slices.Contains(ids, snacks.ID) {
		t.Fatalf("a brand moved into a blocked category is not blocked: %v", ids)
	}

	if left, err := tenancy.UnblockCategory(ctx, publisher.ID, models.CategoryGaming); err != nil || len(left) != 0 {
		t.Fatalf("unblock: %+v, %v", left, err)
	}
	if ids, _ := tenancy.BlockedBrandIDs(ctx, publisher.ID); slices.Contains(ids, betting.ID) {
		t.Fatalf("still blocked after unblocking the category: %v", ids)
	}

	if _, err := tenancy.BlockCategory(ctx, publisher.ID, "betting"); !errors.Is(err, models.ErrInvalidCategory) {
		t.Fatalf("unknown category: %v", err)
	}
	if _, err := tenancy.BlockCategory(ctx, "pub_missing", models.CategoryGaming); !errors.Is(err, models.ErrPublisherNotFound) {
		t.Fatalf("unknown publisher: %v", err)
	}
	if _, err := tenancy.SetBrandCategory(ctx, "brd_missing", models.CategoryGaming); !errors.Is(err, models.ErrBrandNotFound) {
		t.Fatalf("unknown brand: %v", err)
	}
	if _, err := tenancy.CreateBrandInCategory(ctx, "Nowhere", "betting"); !errors.Is(err, models.ErrInvalidCategory) {
		t.Fatalf("create in unknown category: %v", err)
	}
}
