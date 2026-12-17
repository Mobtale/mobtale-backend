package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

func TestIssuedDeliveryIDAcceptsItsOwnUserEvenAfterExpiry(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.mustServingCampaign(t, campaignTerms{pricePaise: 1500, rewardCredits: 6})
	decisioning := f.decisioningWith(func(s *models.Settings) { s.MaxGigs, s.DeliveryTTL = 1, time.Second })
	decision, err := decisioning.Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID})
	if err != nil || len(decision.Gigs) != 1 {
		t.Fatalf("decide: %+v, %v", decision, err)
	}
	token := decision.Gigs[0].DeliveryToken
	time.Sleep(decision.Gigs[0].DeliveryExpiresAt.Sub(time.Now()) + 10*time.Millisecond)
	if _, err := decisioning.VerifyDelivery(ctx, token, f.requester, time.Now()); !errors.Is(err, models.ErrDeliveryInvalid) {
		t.Fatalf("delivery should have expired: %v", err)
	}

	id, issued, err := decisioning.IssuedDeliveryID(ctx, token, f.requester)
	if err != nil || !issued || id == "" || id+"." != token[:len(id)+1] {
		t.Fatalf("own expired delivery: %q, %v, %v", id, issued, err)
	}
	for name, tc := range map[string]struct {
		token     string
		requester models.Requester
	}{
		"another user": {token, f.mustRequester(t, "user-2")},
		"garbage":      {"not-a-delivery", f.requester},
	} {
		if id, issued, err := decisioning.IssuedDeliveryID(ctx, tc.token, tc.requester); err != nil || issued || id != "" {
			t.Errorf("%s: %q, %v, %v", name, id, issued, err)
		}
	}
}
