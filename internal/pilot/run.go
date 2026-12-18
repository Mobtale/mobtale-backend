package pilot

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/config"
)

// Run plays one gig from seeding to payout. Every name and reference carries
// runID, so runs never collide and can share a database.
type Run struct {
	settings    config.Pilot
	adminToken  string
	sdkVersion  string
	dayLocation *time.Location
	client      *Client
	webhooks    *WebhookReceiver
	runID       string
	now         func() time.Time

	brandID        string
	publisherID    string
	appID          string
	placementID    string
	campaignID     string
	secret         string
	partnerUserRef string
	sessionToken   string
	deliveryID     string
	engagementID   string
	redemptionID   string
	redeemedPaise  int64
}
