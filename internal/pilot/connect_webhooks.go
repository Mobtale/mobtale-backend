package pilot

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

// ConnectWebhooks points the publisher's live webhooks at the pilot's
// receiver, as a partner backend would with its own API secret.
func (r *Run) ConnectWebhooks(ctx context.Context) error {
	var endpoint struct {
		SigningSecret string `json:"signingSecret"`
	}
	err := r.client.Call(ctx, Request{
		Method:     http.MethodPut,
		Path:       "/v1/partner/webhook-endpoint",
		Bearer:     r.secret,
		Body:       map[string]any{"url": r.settings.WebhookURL},
		WantStatus: http.StatusOK,
	}, &endpoint)
	var status *UnexpectedStatusError
	if errors.As(err, &status) && status.Status == http.StatusNotFound {
		return fmt.Errorf("webhooks are off on the API; set MOBTALE_WEBHOOK_SIGNING_KEY there: %w", err)
	}
	if err != nil {
		return err
	}
	r.webhooks.SetSigningSecret(endpoint.SigningSecret)
	return nil
}
