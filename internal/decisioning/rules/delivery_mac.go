package rules

import (
	"crypto/hmac"
	"crypto/sha256"
	"strconv"
	"strings"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

// deliveryMACVersion is signed first so the signed fields can change later
// without old and new signatures matching each other.
const deliveryMACVersion = "delivery:v1"

// DeliveryMAC signs everything a delivery binds: who it is for, where, for
// which campaign, on what terms and until when.
func DeliveryMAC(key []byte, d models.Delivery) []byte {
	fields := []string{
		deliveryMACVersion, d.ID, d.CampaignID, d.PartnerUserID, d.PublisherID, d.AppID, d.PlacementID, d.Environment,
		strconv.FormatInt(d.PricePaise, 10), strconv.FormatInt(d.RewardCredits, 10), strconv.FormatInt(d.ExpiresAt.Unix(), 10),
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(strings.Join(fields, "\n")))
	return mac.Sum(nil)
}
