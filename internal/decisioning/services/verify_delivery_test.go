package services_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/services"
)

func TestVerifyDeliveryAcceptsOnlyItsOwnUserBeforeExpiry(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	campaign := f.mustServingCampaign(t, campaignTerms{pricePaise: 1500, rewardCredits: 6})
	decisioning := f.decisioning(1, 0)
	decision, err := decisioning.Decide(ctx, f.requester, models.AdRequest{PlacementID: f.placementID})
	if err != nil || len(decision.Gigs) != 1 {
		t.Fatalf("decide: %+v, %v", decision, err)
	}
	gig := decision.Gigs[0]
	now := time.Now()

	delivery, err := decisioning.VerifyDelivery(ctx, gig.DeliveryToken, f.requester, now)
	if err != nil {
		t.Fatal(err)
	}
	if delivery.CampaignID != campaign.ID || delivery.PricePaise != 1500 || delivery.RewardCredits != 6 || delivery.DecisionID != decision.ID {
		t.Fatalf("got %+v", delivery)
	}

	id, signature, _ := strings.Cut(gig.DeliveryToken, ".")
	flipped := []byte(signature)
	flipped[0] ^= 1
	otherUser := f.mustRequester(t, "user-2")
	otherKey := services.NewDecisioning(f.pool, nil, nil, nil, nil, models.Settings{SigningKey: []byte("another-signing-key-0123456789abcdef")})
	cases := []struct {
		name        string
		decisioning *services.Decisioning
		token       string
		requester   models.Requester
		now         time.Time
	}{
		{"tampered signature", decisioning, id + "." + string(flipped), f.requester, now},
		{"another user", decisioning, gig.DeliveryToken, otherUser, now},
		{"at expiry", decisioning, gig.DeliveryToken, f.requester, gig.DeliveryExpiresAt},
		{"unknown delivery", decisioning, rules.NewID(models.IDPrefixDelivery) + "." + signature, f.requester, now},
		{"signed with another key", otherKey, gig.DeliveryToken, f.requester, now},
		{"garbage", decisioning, "not-a-delivery", f.requester, now},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.decisioning.VerifyDelivery(ctx, tc.token, tc.requester, tc.now); !errors.Is(err, models.ErrDeliveryInvalid) {
				t.Fatalf("got %v, want ErrDeliveryInvalid", err)
			}
		})
	}

	// IssuedDelivery takes the same delivery past its expiry, and still no
	// other user's.
	if d, err := decisioning.IssuedDelivery(ctx, gig.DeliveryToken, f.requester); err != nil || d.ID != delivery.ID {
		t.Fatalf("issued delivery: %+v, %v", d, err)
	}
	if _, err := decisioning.IssuedDelivery(ctx, gig.DeliveryToken, otherUser); !errors.Is(err, models.ErrDeliveryInvalid) {
		t.Fatalf("issued delivery to another user: %v", err)
	}

	// Changing the terms on record breaks the signature, so a raised reward
	// in the database is never paid.
	if _, err := f.pool.Exec(ctx, `UPDATE deliveries SET reward_credits = 600 WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := decisioning.VerifyDelivery(ctx, gig.DeliveryToken, f.requester, now); !errors.Is(err, models.ErrDeliveryInvalid) {
		t.Fatalf("after the reward changed: %v", err)
	}
}
