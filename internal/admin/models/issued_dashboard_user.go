package models

// IssuedDashboardUser carries the only copy of the user's token.
type IssuedDashboardUser struct {
	User  DashboardUser
	Token string
}
