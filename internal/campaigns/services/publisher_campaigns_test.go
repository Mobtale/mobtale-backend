package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

func TestPublisherCampaignsListOnlyCampaignsInItsPlacementsWithTheirPhase(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	publisherID := f.publisherID(t)

	draft := f.mustCreate(t)
	running := f.mustCreate(t)
	f.mustFund(t, running.ID, 100_000, "fund-running")
	if _, err := f.campaigns.ChangeCampaignStatus(ctx, running.ID, models.ActionApprove); err != nil {
		t.Fatal(err)
	}
	upcoming := f.mustCreate(t)
	paused := f.mustCreate(t)
	if _, err := f.pool.Exec(ctx, `UPDATE campaigns SET status = 'active', starts_at = now() + interval '1 day' WHERE id = $1`, upcoming.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(ctx, `UPDATE campaigns SET status = 'paused' WHERE id = $1`, paused.ID); err != nil {
		t.Fatal(err)
	}
	other := newFixture(t)
	elsewhere := other.mustCreate(t)
	if _, err := other.pool.Exec(ctx, `UPDATE campaigns SET status = 'active' WHERE id = $1`, elsewhere.ID); err != nil {
		t.Fatal(err)
	}

	list := func(phase string) []models.PublisherCampaign {
		t.Helper()
		page, err := f.campaigns.PublisherCampaigns(ctx, models.PublisherCampaignFilter{PublisherID: publisherID, Phase: phase, Limit: 100}, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		return page.Items
	}
	all := list("")
	if len(all) != 3 || all[0].ID != paused.ID || all[1].ID != upcoming.ID || all[2].ID != running.ID {
		t.Fatalf("all phases: %+v (draft %s must be left out)", all, draft.ID)
	}
	wantPhase := map[string]string{paused.ID: models.PhasePaused, upcoming.ID: models.PhaseUpcoming, running.ID: models.PhaseRunning}
	for _, c := range all {
		if c.Phase != wantPhase[c.ID] {
			t.Errorf("%s phase %q, want %q", c.ID, c.Phase, wantPhase[c.ID])
		}
		if c.BrandName == "" || len(c.Placements) != 1 || c.Placements[0].ID != f.placementID || c.Placements[0].AppID != f.appID || c.Placements[0].AppName == "" {
			t.Errorf("%s: brand %q, placements %+v", c.ID, c.BrandName, c.Placements)
		}
	}
	for phase, want := range map[string]string{models.PhaseRunning: running.ID, models.PhaseUpcoming: upcoming.ID, models.PhasePaused: paused.ID} {
		if got := list(phase); len(got) != 1 || got[0].ID != want {
			t.Errorf("phase %s: %+v, want only %s", phase, got, want)
		}
	}
	if got := list(models.PhaseEnded); len(got) != 0 {
		t.Errorf("ended: %+v", got)
	}
	if later, err := f.campaigns.PublisherCampaigns(ctx, models.PublisherCampaignFilter{PublisherID: publisherID, Phase: models.PhaseRunning, Limit: 100}, time.Now().Add(48*time.Hour)); err != nil || len(later.Items) != 2 {
		t.Errorf("two days on the upcoming campaign runs too: %+v, %v", later.Items, err)
	}

	first, err := f.campaigns.PublisherCampaigns(ctx, models.PublisherCampaignFilter{PublisherID: publisherID, Limit: 2}, time.Now())
	if err != nil || len(first.Items) != 2 || first.NextCursor == "" {
		t.Fatalf("first page %+v, %v", first, err)
	}
	second, err := f.campaigns.PublisherCampaigns(ctx, models.PublisherCampaignFilter{PublisherID: publisherID, Limit: 2, Cursor: first.NextCursor}, time.Now())
	if err != nil || len(second.Items) != 1 || second.Items[0].ID != running.ID || second.NextCursor != "" {
		t.Fatalf("second page %+v, %v", second, err)
	}
	if _, err := f.campaigns.PublisherCampaigns(ctx, models.PublisherCampaignFilter{PublisherID: publisherID, Phase: "active"}, time.Now()); !errors.Is(err, models.ErrInvalidPhase) {
		t.Fatalf("unknown phase: %v", err)
	}
}
