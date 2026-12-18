package pilot

import (
	"context"
	"fmt"
	"net/http"
)

// SettlePublisher checks what Mobtale owes the publisher, records a payout
// of all of it and checks nothing is owed after. The revenue share depends
// on config, so only its sign is checked.
func (r *Run) SettlePublisher(ctx context.Context) error {
	owed, err := r.payable(ctx)
	if err != nil {
		return err
	}
	if owed.RedeemedPaise != r.redeemedPaise || owed.RevenueSharePaise <= 0 || owed.OwedPaise != owed.RedeemedPaise+owed.RevenueSharePaise || owed.PaidOutPaise != 0 {
		return fmt.Errorf("payable %+v, want the %d paise redeemed plus a share above 0, nothing paid out", owed, r.redeemedPaise)
	}

	payout := map[string]any{"payoutRef": "pilot-payout-" + r.runID, "amountPaise": owed.OwedPaise}
	if err := r.admin(ctx, http.MethodPost, "/v1/admin/publishers/"+r.publisherID+"/payouts", payout, http.StatusCreated, nil); err != nil {
		return err
	}

	after, err := r.payable(ctx)
	if err != nil {
		return err
	}
	if after.OwedPaise != 0 || after.PaidOutPaise != owed.OwedPaise {
		return fmt.Errorf("payable after payout %+v, want nothing owed and %d paid out", after, owed.OwedPaise)
	}
	return nil
}
