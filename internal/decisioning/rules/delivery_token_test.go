package rules_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

var testKey = []byte("0123456789abcdef0123456789abcdef")

func testDelivery() models.Delivery {
	return models.Delivery{
		ID: rules.NewID(models.IDPrefixDelivery), CampaignID: "cmp_1", PartnerUserID: "pu_1", PublisherID: "pub_1",
		AppID: "app_1", PlacementID: "plc_1", Environment: "live", PricePaise: 1000, RewardCredits: 4,
		ExpiresAt: time.Date(2026, 12, 17, 12, 30, 0, 0, time.UTC),
	}
}

func TestDeliveryTokenRoundTrips(t *testing.T) {
	d := testDelivery()
	token := rules.DeliveryToken(testKey, d)
	id, mac, err := rules.ParseDeliveryToken(token)
	if err != nil || id != d.ID {
		t.Fatalf("parse %q: %q, %v", token, id, err)
	}
	if string(mac) != string(rules.DeliveryMAC(testKey, d)) {
		t.Fatal("parsed signature differs")
	}
	if strings.Contains(token, d.PartnerUserID) {
		t.Fatal("token carries the user")
	}
}

func TestDeliveryMACCoversEveryBoundField(t *testing.T) {
	base := testDelivery()
	changes := map[string]func(*models.Delivery){
		"campaign":    func(d *models.Delivery) { d.CampaignID = "cmp_2" },
		"user":        func(d *models.Delivery) { d.PartnerUserID = "pu_2" },
		"publisher":   func(d *models.Delivery) { d.PublisherID = "pub_2" },
		"app":         func(d *models.Delivery) { d.AppID = "app_2" },
		"placement":   func(d *models.Delivery) { d.PlacementID = "plc_2" },
		"environment": func(d *models.Delivery) { d.Environment = "sandbox" },
		"price":       func(d *models.Delivery) { d.PricePaise++ },
		"reward":      func(d *models.Delivery) { d.RewardCredits++ },
		"expiry":      func(d *models.Delivery) { d.ExpiresAt = d.ExpiresAt.Add(time.Second) },
	}
	want := string(rules.DeliveryMAC(testKey, base))
	for name, change := range changes {
		d := base
		change(&d)
		if string(rules.DeliveryMAC(testKey, d)) == want {
			t.Errorf("changing the %s kept the same signature", name)
		}
	}
	if string(rules.DeliveryMAC([]byte("another-key-another-key-another-k"), base)) == want {
		t.Error("another key gave the same signature")
	}
}

func TestParseDeliveryTokenRejectsMalformedTokens(t *testing.T) {
	good := rules.DeliveryToken(testKey, testDelivery())
	id, sig, _ := strings.Cut(good, ".")
	for name, token := range map[string]string{
		"empty":           "",
		"no signature":    id,
		"wrong prefix":    "cmp_" + strings.TrimPrefix(id, models.IDPrefixDelivery) + "." + sig,
		"short id":        models.IDPrefixDelivery + "abc." + sig,
		"not hex":         models.IDPrefixDelivery + strings.Repeat("z", 24) + "." + sig,
		"bad base64":      id + ".!!!",
		"short signature": id + "." + sig[:10],
	} {
		if _, _, err := rules.ParseDeliveryToken(token); !errors.Is(err, models.ErrDeliveryInvalid) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}
