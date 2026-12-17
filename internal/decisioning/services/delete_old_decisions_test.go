package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

func TestDeleteOldDecisionsKeepsThoseWithDeliveries(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	d := f.decisioning(3, 0)
	empty, err := d.Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID})
	if err != nil {
		t.Fatal(err)
	}
	f.mustServingCampaign(t, campaignTerms{})
	served, err := d.Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID})
	if err != nil || len(served.Gigs) != 1 {
		t.Fatalf("served: %+v, %v", served, err)
	}
	recent, err := d.Decide(ctx, f.mustRequester(t, "user-2"), models.AdRequest{PlacementID: f.placementID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(ctx, `UPDATE ad_decisions SET created_at = now() - interval '100 days' WHERE id IN ($1, $2)`, empty.ID, served.ID); err != nil {
		t.Fatal(err)
	}

	if _, err := d.DeleteOldDecisions(ctx, 90*24*time.Hour, 1); err != nil {
		t.Fatal(err)
	}
	for id, wantKept := range map[string]bool{empty.ID: false, served.ID: true, recent.ID: true} {
		var exists bool
		if err := f.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM ad_decisions WHERE id = $1)`, id).Scan(&exists); err != nil || exists != wantKept {
			t.Fatalf("decision %s kept = %v, %v; want %v", id, exists, err, wantKept)
		}
	}
}
