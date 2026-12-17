package app

import (
	"context"
	"time"

	redemptionservices "github.com/Mobtale/mobtale-backend/internal/redemption/services"
)

// CreditReservations tells credits what open redemptions hold. Credits is
// built before redemption (which spends through it), so Redemptions is set
// after both exist; until then nothing is reserved.
type CreditReservations struct {
	Redemptions *redemptionservices.Redemptions
}

func (c *CreditReservations) ReservedPaise(ctx context.Context, partnerUserID string) (int64, error) {
	if c.Redemptions == nil {
		return 0, nil
	}
	return c.Redemptions.ReservedPaise(ctx, partnerUserID, time.Now())
}
