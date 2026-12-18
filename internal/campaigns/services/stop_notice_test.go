package services_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

func TestStoppingAServingCampaignTellsItsPublishers(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	notifier := &recordingNotifier{}
	campaigns := f.withNotifier(notifier)
	campaign := f.mustCreate(t)
	f.mustFund(t, campaign.ID, 10*testPricePaise, "fund")
	publisherID := f.publisherID(t)

	for _, action := range []string{models.ActionApprove, models.ActionPause, models.ActionResume, models.ActionEnd} {
		if _, err := campaigns.ChangeCampaignStatus(ctx, campaign.ID, action); err != nil {
			t.Fatalf("%s: %v", action, err)
		}
	}
	if len(notifier.stops) != 2 {
		t.Fatalf("got %d notices %+v, want one for the pause and one for the end", len(notifier.stops), notifier.stops)
	}
	for i, want := range []string{models.StatusPaused, models.StatusEnded} {
		got := notifier.stops[i]
		if got.CampaignID != campaign.ID || got.BrandID != f.brandID || got.Status != want || got.At.IsZero() {
			t.Errorf("notice %d: %+v, want %s", i, got, want)
		}
		if wantPlacements := map[string][]string{publisherID: {f.placementID}}; !reflect.DeepEqual(got.PlacementsByPublisher, wantPlacements) {
			t.Errorf("notice %d placements %v, want %v", i, got.PlacementsByPublisher, wantPlacements)
		}
	}
}

func TestEndingACampaignThatWasNotServingTellsNoOne(t *testing.T) {
	f := newFixture(t)
	notifier := &recordingNotifier{}
	campaign := f.mustCreate(t)
	if _, err := f.withNotifier(notifier).ChangeCampaignStatus(context.Background(), campaign.ID, models.ActionEnd); err != nil {
		t.Fatal(err)
	}
	if len(notifier.stops) != 0 {
		t.Fatalf("a draft ended: got notices %+v, want none", notifier.stops)
	}
}

// A notice that cannot be written undoes the pause, so no publisher keeps
// showing a campaign it was never told about.
func TestAFailedNoticeLeavesTheCampaignServing(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	campaign := f.mustCreate(t)
	f.mustFund(t, campaign.ID, 10*testPricePaise, "fund")
	if _, err := f.campaigns.ChangeCampaignStatus(ctx, campaign.ID, models.ActionApprove); err != nil {
		t.Fatal(err)
	}
	broken := errors.New("outbox down")
	if _, err := f.withNotifier(&recordingNotifier{fail: broken}).ChangeCampaignStatus(ctx, campaign.ID, models.ActionPause); !errors.Is(err, broken) {
		t.Fatalf("pause: err %v, want %v", err, broken)
	}
	got, err := f.campaigns.GetCampaign(ctx, campaign.ID)
	if err != nil || got.Status != models.StatusActive {
		t.Fatalf("after a failed notice: %q %v, want still active", got.Status, err)
	}
}
