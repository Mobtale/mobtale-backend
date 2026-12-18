package models

import "context"

// Reservations reports the credits a user's open redemptions hold. Redemption
// provides it; until it is wired, nothing is reserved.
type Reservations interface {
	ReservedPaise(ctx context.Context, partnerUserID string) (int64, error)
}
