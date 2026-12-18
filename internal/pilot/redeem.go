package pilot

import (
	"context"
	"fmt"
	"net/http"
)

// Redeem reserves part of the reward against an order and confirms it, as a
// partner checkout would, then checks what is left.
func (r *Run) Redeem(ctx context.Context) error {
	var reserved struct {
		RedemptionID string `json:"redemptionId"`
		Status       string `json:"status"`
		AmountPaise  int64  `json:"amountPaise"`
	}
	body := map[string]any{"partnerUserRef": r.partnerUserRef, "orderRef": "pilot-order-" + r.runID, "amountCredits": r.settings.RedeemCredits}
	if err := r.client.Call(ctx, Request{Method: http.MethodPost, Path: "/v1/redemptions", Bearer: r.secret, Body: body, WantStatus: http.StatusCreated}, &reserved); err != nil {
		return err
	}
	if reserved.Status != "reserved" || reserved.AmountPaise <= 0 {
		return fmt.Errorf("reserve: %+v, want reserved with a value in paise", reserved)
	}
	r.redemptionID, r.redeemedPaise = reserved.RedemptionID, reserved.AmountPaise

	held, err := r.balance(ctx)
	if err != nil {
		return err
	}
	if held.ReservedCredits != r.settings.RedeemCredits || held.AvailableCredits != r.settings.RewardCredits-r.settings.RedeemCredits {
		return fmt.Errorf("balance while reserved %+v, want %d held", held, r.settings.RedeemCredits)
	}

	var confirmed struct {
		Status string `json:"status"`
	}
	if err := r.client.Call(ctx, Request{Method: http.MethodPost, Path: "/v1/redemptions/" + r.redemptionID + "/confirm", Bearer: r.secret,
		WantStatus: http.StatusOK}, &confirmed); err != nil {
		return err
	}
	if confirmed.Status != "confirmed" {
		return fmt.Errorf("confirm: status %q, want confirmed", confirmed.Status)
	}

	left, err := r.balance(ctx)
	if err != nil {
		return err
	}
	want := r.settings.RewardCredits - r.settings.RedeemCredits
	if left.BalanceCredits != want || left.AvailableCredits != want || left.ReservedCredits != 0 {
		return fmt.Errorf("balance after confirm %+v, want %d left and nothing held", left, want)
	}
	return nil
}
