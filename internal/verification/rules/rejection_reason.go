package rules

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/verification/models"
)

// RejectionReason is why a completion at now must be rejected, or "" when it
// passes: it must come from the device that started it, and no sooner than
// the minimum watch time after the server-recorded start.
func RejectionReason(e models.Engagement, deviceIDHash string, terms models.CampaignTerms, s models.Settings, now time.Time) string {
	if deviceIDHash != e.DeviceIDHash {
		return models.RejectionDeviceMismatch
	}
	if now.Sub(e.StartedAt) < MinWatch(terms.VideoDurationMs, s.MinWatchBasisPoints) {
		return models.RejectionTooFast
	}
	return ""
}
