package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestCreateCampaignRefusesAPlacementThatDoesNotTakeItsGigType(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	// Tenancy only accepts video_poll today, so a placement for another gig
	// type is written directly, as one will be once more gig types exist.
	otherID := rules.NewID("plc_")
	if _, err := f.pool.Exec(ctx, `INSERT INTO placements (id, app_id, name, gig_types) VALUES ($1, $2, 'Installs', '{app_install}')`, otherID, f.appID); err != nil {
		t.Fatal(err)
	}
	input := f.validInput()
	input.PlacementIDs = []string{f.placementID, otherID}
	if _, err := f.campaigns.CreateCampaign(ctx, input); !errors.Is(err, models.ErrPlacementGigType) {
		t.Fatalf("err = %v, want ErrPlacementGigType", err)
	}
}
