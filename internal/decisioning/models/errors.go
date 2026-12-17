package models

import "errors"

var (
	ErrInvalidPlacementID = errors.New("decisioning: placementId is required")
	ErrInvalidMaxGigs     = errors.New("decisioning: maxGigs must be 1 to 3")
	ErrPlacementNotFound  = errors.New("decisioning: placement not found in this app")
	ErrDeliveryInvalid    = errors.New("decisioning: delivery is unknown, tampered with, expired or not issued to this user")
	ErrDeliveryCompleted  = errors.New("decisioning: delivery was already completed")
	ErrDailyCapReached    = errors.New("decisioning: the user has reached a daily completion cap")
)
