package pilot

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// PlayGig does what the SDK does: open a session, read the partner config,
// ask for a gig, start it, watch the whole video and answer the poll.
func (r *Run) PlayGig(ctx context.Context) error {
	var session struct {
		SessionToken string `json:"sessionToken"`
	}
	if err := r.client.Call(ctx, Request{Method: http.MethodPost, Path: "/v1/sdk/sessions", Bearer: r.secret,
		Body: map[string]any{"partnerUserRef": r.partnerUserRef}, WantStatus: http.StatusCreated}, &session); err != nil {
		return err
	}
	r.sessionToken = session.SessionToken

	if err := r.client.Call(ctx, Request{Method: http.MethodGet, Path: "/v1/partner/config", Bearer: r.sessionToken,
		Headers: r.sdkHeaders(), WantStatus: http.StatusOK}, nil); err != nil {
		return err
	}

	optionID, err := r.askForGig(ctx)
	if err != nil {
		return err
	}

	var started struct {
		EngagementID string `json:"engagementId"`
		StartToken   string `json:"startToken"`
	}
	if err := r.client.Call(ctx, Request{Method: http.MethodPost, Path: "/v1/engagement-sessions", Bearer: r.sessionToken,
		Headers: r.sdkHeaders(), Body: map[string]any{"deliveryId": r.deliveryID}, WantStatus: http.StatusCreated}, &started); err != nil {
		return err
	}
	r.engagementID = started.EngagementID

	select {
	case <-time.After(r.settings.VideoDuration):
	case <-ctx.Done():
		return ctx.Err()
	}

	var completed struct {
		Status        string `json:"status"`
		CreditsEarned int64  `json:"creditsEarned"`
	}
	body := map[string]any{
		"startToken":        started.StartToken,
		"answerOptionId":    optionID,
		"idempotencyKey":    "pilot-complete-" + r.runID,
		"clientCompletedAt": r.now().UTC().Format(time.RFC3339),
	}
	if err := r.client.Call(ctx, Request{Method: http.MethodPost, Path: "/v1/engagements/" + r.engagementID + "/complete", Bearer: r.sessionToken,
		Headers: r.sdkHeaders(), Body: body, WantStatus: http.StatusOK}, &completed); err != nil {
		return err
	}
	if completed.Status != "verified" || completed.CreditsEarned != r.settings.RewardCredits {
		return fmt.Errorf("complete: status %q with %d credits, want verified with %d", completed.Status, completed.CreditsEarned, r.settings.RewardCredits)
	}
	return nil
}

// askForGig keeps the delivery of the seeded campaign and returns the id of
// its first poll option.
func (r *Run) askForGig(ctx context.Context) (string, error) {
	var ad struct {
		Gigs []struct {
			DeliveryID string `json:"deliveryId"`
			Poll       struct {
				Options []struct {
					OptionID string `json:"optionId"`
				} `json:"options"`
			} `json:"poll"`
		} `json:"gigs"`
		EmptyReason string `json:"emptyReason"`
	}
	err := r.client.Call(ctx, Request{Method: http.MethodPost, Path: "/v1/ad-requests", Bearer: r.sessionToken,
		Headers: r.sdkHeaders(), Body: map[string]any{"placementId": r.placementID}, WantStatus: http.StatusOK}, &ad)
	var status *UnexpectedStatusError
	if errors.As(err, &status) && status.Status == http.StatusNotFound {
		return "", fmt.Errorf("ad requests are off on the API; set MOBTALE_DELIVERY_SIGNING_KEY there: %w", err)
	}
	if err != nil {
		return "", err
	}
	if len(ad.Gigs) == 0 || len(ad.Gigs[0].Poll.Options) == 0 {
		return "", fmt.Errorf("ad request: no gig with a poll served (empty reason %q)", ad.EmptyReason)
	}
	r.deliveryID = ad.Gigs[0].DeliveryID
	return ad.Gigs[0].Poll.Options[0].OptionID, nil
}
