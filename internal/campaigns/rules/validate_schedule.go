package rules

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

func ValidateSchedule(startsAt time.Time, endsAt *time.Time, now time.Time) error {
	if startsAt.IsZero() {
		return models.ErrInvalidSchedule
	}
	if endsAt != nil && (!endsAt.After(startsAt) || !endsAt.After(now)) {
		return models.ErrInvalidSchedule
	}
	return nil
}
