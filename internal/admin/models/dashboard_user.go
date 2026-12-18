package models

import "time"

type DashboardUser struct {
	ID          string
	Name        string
	Role        string
	BrandID     string
	PublisherID string
	// TokenPrefix is the start of the token, so a user can be matched to a
	// token they hold without the token itself being kept.
	TokenPrefix string
	CreatedAt   time.Time
	DisabledAt  *time.Time
}
