package rules

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

// PhaseOf is where a campaign that is not a draft stands at now. An active
// campaign past its end time reads as ended before the expiry job ends it.
func PhaseOf(status string, startsAt time.Time, endsAt *time.Time, now time.Time) string {
	switch {
	case status == models.StatusEnded:
		return models.PhaseEnded
	case status == models.StatusPaused:
		return models.PhasePaused
	case endsAt != nil && !endsAt.After(now):
		return models.PhaseEnded
	case startsAt.After(now):
		return models.PhaseUpcoming
	default:
		return models.PhaseRunning
	}
}
