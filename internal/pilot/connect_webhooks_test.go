package pilot

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestConnectWebhooksSetsTheReceiversSecret(t *testing.T) {
	run, api := newTestRun(t)
	run.secret = testPartnerSecret
	if err := run.ConnectWebhooks(context.Background()); err != nil {
		t.Fatal(err)
	}
	if run.webhooks.signingSecret != testSigningSecret || api.body("PUT /v1/partner/webhook-endpoint")["url"] != testSettings.WebhookURL {
		t.Fatalf("secret %q, body %v", run.webhooks.signingSecret, api.body("PUT /v1/partner/webhook-endpoint"))
	}
}

func TestConnectWebhooksSaysWhenWebhooksAreOff(t *testing.T) {
	run, api := newTestRun(t)
	run.secret = testPartnerSecret
	api.override("PUT /v1/partner/webhook-endpoint", statusAnswer(http.StatusNotFound, `{"code":"NOT_FOUND"}`))
	if err := run.ConnectWebhooks(context.Background()); err == nil || !strings.Contains(err.Error(), "MOBTALE_WEBHOOK_SIGNING_KEY") {
		t.Fatalf("err = %v, want a hint to set the signing key", err)
	}
}
