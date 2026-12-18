package pilot

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// CheckEarned reads the wallet and its history as the partner backend does:
// the reward is there, once, and nothing is held.
func (r *Run) CheckEarned(ctx context.Context) error {
	b, err := r.balance(ctx)
	if err != nil {
		return err
	}
	if b.BalanceCredits != r.settings.RewardCredits || b.AvailableCredits != r.settings.RewardCredits || b.ReservedCredits != 0 {
		return fmt.Errorf("balance %+v, want %d credits, all available", b, r.settings.RewardCredits)
	}

	var history struct {
		Items []struct {
			Type          string `json:"type"`
			AmountCredits int64  `json:"amountCredits"`
		} `json:"items"`
	}
	if err := r.client.Call(ctx, Request{Method: http.MethodGet, Path: "/v1/credits/transactions?partnerUserRef=" + url.QueryEscape(r.partnerUserRef),
		Bearer: r.secret, WantStatus: http.StatusOK}, &history); err != nil {
		return err
	}
	if len(history.Items) != 1 || history.Items[0].Type != "earned" || history.Items[0].AmountCredits != r.settings.RewardCredits {
		return fmt.Errorf("transactions %+v, want one earned item of %d credits", history.Items, r.settings.RewardCredits)
	}
	return nil
}
