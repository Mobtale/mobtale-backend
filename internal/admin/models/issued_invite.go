package models

import "time"

// IssuedInvite carries the only copy of the invite code.
type IssuedInvite struct {
	User      DashboardUser
	Code      string
	ExpiresAt time.Time
}
