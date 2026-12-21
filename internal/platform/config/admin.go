package config

import "time"

// Token is the bootstrap admin token: it acts as a super admin and turns the
// admin and dashboard routes on. Empty keeps them off.
type Admin struct {
	Token string
	// Page sizes for admin lists: used when none is asked for, and the most
	// one page may hold.
	PageSizeDefault int
	PageSizeMax     int
	// Dashboard sign-in: how long a session and an invite code last, and how
	// many wrong passwords in a row lock an account for how long.
	SessionTTL        time.Duration
	InviteTTL         time.Duration
	SignInMaxFailures int
	SignInLockout     time.Duration
}
