package rules_test

import (
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

func TestIsDeliveryFor(t *testing.T) {
	d := testDelivery()
	owner := models.Requester{PartnerUserID: "pu_1", PublisherID: "pub_1", AppID: "app_1", Environment: "live"}
	before := d.ExpiresAt.Add(-time.Second)
	if !rules.IsDeliveryFor(d, owner, before) {
		t.Fatal("refused its own user before expiry")
	}
	if rules.IsDeliveryFor(d, owner, d.ExpiresAt) {
		t.Fatal("accepted at the expiry time")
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
		if rules.IsDeliveryFor(d, r, before) {
			t.Errorf("accepted another %s", name)
		}
	}
}
