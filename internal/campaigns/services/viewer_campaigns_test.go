package services_test

import (
	"context"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

func TestViewerCampaignsShowABrandOnlyItsOwn(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	mine := f.mustCreate(t)
	other := newFixture(t)
	theirs := other.mustCreate(t)

	page, err := f.campaigns.ViewerCampaigns(ctx, models.Viewer{BrandID: f.brandID}, models.ListFilter{BrandID: other.brandID, Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != mine.ID {
		t.Fatalf("a brand asking for another brand got %+v, want only its own campaign %s", page.Items, mine.ID)
	}

	all, err := f.campaigns.ViewerCampaigns(ctx, models.Viewer{}, models.ListFilter{BrandID: other.brandID, Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	if len(all.Items) != 1 || all.Items[0].ID != theirs.ID {
		t.Fatalf("a super admin asking for a brand got %+v, want %s", all.Items, theirs.ID)
	}
}
