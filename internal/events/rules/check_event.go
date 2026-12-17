package rules

import (
	"errors"
	"unicode/utf8"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

const (
	// maxSDKIDLength matches the eventId and engagementId limits in
	// api/openapi.yaml and the checks in migration 0007.
	maxSDKIDLength = 64
	// maxDeliveryTokenLength is well above a signed deliveryId, so only
	// junk is refused.
	maxDeliveryTokenLength = 256
)

// CheckEvent returns the event's properties as JSON, or why it is invalid.
func CheckEvent(e models.Event, s models.Settings) ([]byte, error) {
	switch {
	case e.EventID == "" || utf8.RuneCountInString(e.EventID) > maxSDKIDLength:
		return nil, errors.New("eventId must be 1 to 64 characters")
	case e.Sequence == nil || *e.Sequence < 0:
		return nil, errors.New("sequence must be 0 or more")
	case !IsKnownEventName(e.Name):
		return nil, errors.New("name is not a known event")
	case e.OccurredAt.IsZero():
		return nil, errors.New("occurredAt is required")
	case utf8.RuneCountInString(e.EngagementID) > maxSDKIDLength:
		return nil, errors.New("engagementId must be at most 64 characters")
	case len(e.DeliveryToken) > maxDeliveryTokenLength:
		return nil, errors.New("deliveryId is too long")
	}
	return EncodeProperties(e.Properties, s)
}
