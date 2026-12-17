package rules

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

// IsDeliveryFor says whether the delivery was issued to this session's user,
// publisher, app and environment and has not expired.
func IsDeliveryFor(d models.Delivery, r models.Requester, now time.Time) bool {
	return IsIssuedTo(d, r) && now.Before(d.ExpiresAt)
}
