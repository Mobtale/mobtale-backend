package models

import "time"

type Settings struct {
	// BootstrapToken is MOBTALE_ADMIN_TOKEN; it acts as a super admin.
	BootstrapToken  string
	PageSizeDefault int
	PageSizeMax     int
	// SessionTTL is how long a signed-in session lasts.
	SessionTTL time.Duration
	// InviteTTL is how long an invite code can be used.
	InviteTTL time.Duration
	// SignInMaxFailures wrong passwords in a row lock the account for SignInLockout.
	SignInMaxFailures int
	SignInLockout     time.Duration
	// PasswordCost is the bcrypt cost; tests use the lowest.
	PasswordCost int
}
