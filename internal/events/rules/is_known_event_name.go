package rules

import "github.com/Mobtale/mobtale-backend/internal/events/models"

func IsKnownEventName(name string) bool {
	switch name {
	case models.EventSDKInitialized, models.EventSDKInitFailed, models.EventGigZoneOpened,
		models.EventGigImpression, models.EventGigOpened, models.EventGigStarted, models.EventGigProgress,
		models.EventGigAbandoned, models.EventGigCompleted, models.EventCreditsRedeemed, models.EventErrorOccurred:
		return true
	}
	return false
}
