package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

func TestListCampaignsPagesNewestFirstAndFilters(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	var ids []string
	for range 4 {
		ids = append(ids, f.mustCreate(t).ID)
	}
	f.mustFund(t, ids[3], 4000, "k")
	if _, err := f.campaigns.ChangeCampaignStatus(ctx, ids[3], models.ActionApprove); err != nil {
		t.Fatal(err)
	}

	first, err := f.campaigns.ListCampaigns(ctx, models.ListFilter{BrandID: f.brandID})
	if err != nil || len(first.Items) != testPageSizeDefault || first.NextCursor == "" {
		t.Fatalf("first page: %d items, cursor %q, err %v; want %d and a cursor", len(first.Items), first.NextCursor, err, testPageSizeDefault)
	}
	if first.Items[0].ID != ids[3] || first.Items[0].BudgetPaise != 4000 || !first.Items[0].ServingNow {
		t.Fatalf("newest item = %+v; want the funded, active campaign first", first.Items[0])
	}
	second, err := f.campaigns.ListCampaigns(ctx, models.ListFilter{BrandID: f.brandID, Cursor: first.NextCursor, Limit: 50})
	if err != nil || len(second.Items) != 2 || second.NextCursor != "" {
		t.Fatalf("second page: %d items, cursor %q, err %v; want the last 2 and no cursor", len(second.Items), second.NextCursor, err)
	}
	if second.Items[1].ID != ids[0] {
		t.Fatalf("oldest = %s, want %s", second.Items[1].ID, ids[0])
	}

	capped, _ := f.campaigns.ListCampaigns(ctx, models.ListFilter{BrandID: f.brandID, Limit: 50})
	if len(capped.Items) != testPageSizeMax {
		t.Fatalf("limit 50 gave %d items, want the max %d", len(capped.Items), testPageSizeMax)
	}
	active, _ := f.campaigns.ListCampaigns(ctx, models.ListFilter{BrandID: f.brandID, Status: models.StatusActive})
	if len(active.Items) != 1 || active.Items[0].ID != ids[3] {
		t.Fatalf("active filter = %d items, want only %s", len(active.Items), ids[3])
	}
	for _, bad := range []models.ListFilter{{Status: "live"}, {Cursor: "not-a-cursor"}} {
		if _, err := f.campaigns.ListCampaigns(ctx, bad); !errors.Is(err, models.ErrInvalidListFilter) {
			t.Errorf("%+v: err = %v, want ErrInvalidListFilter", bad, err)
		}
	}
}
