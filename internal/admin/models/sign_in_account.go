package models

import "time"

// SignInAccount is what a sign-in or invite check needs of a user.
type SignInAccount struct {
	User            DashboardUser
	PasswordHash    string
	InviteCodeHash  string
	InviteExpiresAt *time.Time
	FailedSignIns   int
	LockedUntil     *time.Time
}
