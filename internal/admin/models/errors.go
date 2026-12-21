package models

import "errors"

var (
	ErrInvalidToken       = errors.New("admin token is missing or wrong")
	ErrForbidden          = errors.New("this dashboard user may not use this route")
	ErrInvalidName        = errors.New("name must be 1 to 100 characters")
	ErrInvalidRole        = errors.New("role must be super_admin, brand or publisher")
	ErrInvalidScope       = errors.New("a brand user needs only brandId, a publisher user only publisherId, a super admin neither")
	ErrBrandNotFound      = errors.New("brand not found")
	ErrPublisherNotFound  = errors.New("publisher not found")
	ErrUserNotFound       = errors.New("dashboard user not found")
	ErrInvalidReason      = errors.New("reason must be 1 to 500 characters")
	ErrInvalidAuditCursor = errors.New("before must be a whole number of 1 or more")
	ErrInvalidEmail       = errors.New("email must be an address like name@example.com")
	ErrInvalidPassword    = errors.New("password must be 10 to 128 characters")
	ErrInvalidTeamRole    = errors.New("teamRole must be owner, editor or viewer")
	ErrEmailTaken         = errors.New("a dashboard user already has this email")
	ErrInvalidCredentials = errors.New("email or password is wrong, or there were too many tries; wait 15 minutes and try again")
	ErrInvalidInvite      = errors.New("email or invite code is wrong, or the code has expired; ask for a new one")
	ErrReadOnly           = errors.New("viewers can look but not change anything")
	ErrNotTeamOwner       = errors.New("only an owner of this brand or publisher can manage its team")
	ErrLastOwner          = errors.New("every brand and publisher keeps at least one active owner")
	ErrOwnAccount         = errors.New("you can't disable your own account")
	ErrNoPassword         = errors.New("this account signs in with a token, not a password")
	ErrWrongPassword      = errors.New("the current password is wrong")
	ErrNotInvited         = errors.New("this person has already set a password")
)
