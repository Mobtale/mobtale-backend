package models

import "context"

// DeliveryChecker returns the id of the delivery a signed deliveryId names,
// and false when that delivery was not issued to the requester. Expired
// deliveries still count: an SDK may report on a gig after its offer ends.
type DeliveryChecker interface {
	IssuedDeliveryID(ctx context.Context, token string, r Requester) (string, bool, error)
}
