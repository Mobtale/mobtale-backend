package pilot

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/config"
)

// NewRun takes the SDK version to send and the business time zone that the
// event reports count days in, both as the API is configured.
func NewRun(settings config.Pilot, adminToken, sdkVersion string, dayLocation *time.Location, client *Client, webhooks *WebhookReceiver, runID string, now func() time.Time) *Run {
	return &Run{
		settings:       settings,
		adminToken:     adminToken,
		sdkVersion:     sdkVersion,
		dayLocation:    dayLocation,
		client:         client,
		webhooks:       webhooks,
		runID:          runID,
		now:            now,
		partnerUserRef: "pilot-user-" + runID,
	}
}
