package app

import (
	"context"

	adminservices "github.com/Mobtale/mobtale-backend/internal/admin/services"
)

// DecisioningControl stops gig delivery while an admin's emergency stop is active.
type DecisioningControl struct {
	Admin *adminservices.Admin
}

func (c DecisioningControl) DeliveryStopped(ctx context.Context) (bool, error) {
	return c.Admin.DeliveryStopped(ctx)
}
