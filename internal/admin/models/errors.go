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
)
