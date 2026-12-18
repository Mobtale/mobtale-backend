package models

import "context"

// DeliveryControl says whether Mobtale has stopped all gig delivery, such as
// by an admin's emergency stop.
type DeliveryControl interface {
	DeliveryStopped(ctx context.Context) (bool, error)
}
