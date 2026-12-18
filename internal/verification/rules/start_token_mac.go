package rules

import (
	"crypto/hmac"
	"crypto/sha256"
	"strconv"
	"strings"

	"github.com/Mobtale/mobtale-backend/internal/verification/models"
)

// startTokenMACVersion is signed first. It differs from the delivery
// signature's version, so one key can sign both and neither passes for the
// other.
const startTokenMACVersion = "start:v1"

// StartTokenMAC signs who started which delivery, when, and until when the
// start counts.
func StartTokenMAC(key []byte, e models.Engagement) []byte {
	fields := []string{
		startTokenMACVersion, e.ID, e.DeliveryID, e.PartnerUserID, e.AppID,
		strconv.FormatInt(e.StartedAt.UnixMicro(), 10), strconv.FormatInt(e.StartTokenExpiresAt.UnixMicro(), 10),
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(strings.Join(fields, "\n")))
	return mac.Sum(nil)
}
