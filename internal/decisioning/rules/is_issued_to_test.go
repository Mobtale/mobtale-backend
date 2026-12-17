package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

func TestIsIssuedTo(t *testing.T) {
	d := testDelivery()
	owner := models.Requester{PartnerUserID: "pu_1", PublisherID: "pub_1", AppID: "app_1", Environment: "live"}
	if !rules.IsIssuedTo(d, owner) {
		t.Fatal("refused its own user")
	}
	others := map[string]func(*models.Requester){
		"user":        func(r *models.Requester) { r.PartnerUserID = "pu_2" },
		"publisher":   func(r *models.Requester) { r.PublisherID = "pub_2" },
		"app":         func(r *models.Requester) { r.AppID = "app_2" },
		"environment": func(r *models.Requester) { r.Environment = "sandbox" },
	}
	for name, change := range others {
		r := owner
		change(&r)
		if rules.IsIssuedTo(d, r) {
			t.Errorf("accepted another %s", name)
		}
	}
}
