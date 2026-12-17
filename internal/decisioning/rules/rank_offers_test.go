package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

func TestRankOffersKeepsOpenDeliveries(t *testing.T) {
	open := &models.Delivery{ID: "dlv_1"}
	ranked := rules.RankOffers([]models.Offer{
		{Candidate: models.Candidate{CampaignID: "cmp_a", PricePaise: 1000}, Open: open},
		{Candidate: models.Candidate{CampaignID: "cmp_b", PricePaise: 2000}},
	})
	if len(ranked) != 2 || ranked[0].Candidate.CampaignID != "cmp_b" || ranked[1].Open != open {
		t.Fatalf("got %+v", ranked)
	}
}
