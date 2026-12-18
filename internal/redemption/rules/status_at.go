package rules

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/redemption/models"
)

// StatusAt is a redemption's status at now: a reservation past its expiry is
// expired even before the worker marks it.
func StatusAt(r models.Redemption, now time.Time) string {
	if r.Status == models.StatusReserved && !now.Before(r.ExpiresAt) {
		return models.StatusExpired
	}
	return r.Status
}
