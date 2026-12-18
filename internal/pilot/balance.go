package pilot

import (
	"context"
	"net/http"
	"net/url"
)

// balance reads the user's wallet with the partner's secret.
func (r *Run) balance(ctx context.Context) (walletBalance, error) {
	var b walletBalance
	err := r.client.Call(ctx, Request{Method: http.MethodGet, Path: "/v1/credits/balance?partnerUserRef=" + url.QueryEscape(r.partnerUserRef),
		Bearer: r.secret, WantStatus: http.StatusOK}, &b)
	return b, err
}
