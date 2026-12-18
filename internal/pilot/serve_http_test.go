package pilot

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	webhookmodels "github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

func TestReceiverKeepsSignedWebhooksAndRejectsTheRest(t *testing.T) {
	w := NewWebhookReceiver()

	early := httptest.NewRecorder()
	w.ServeHTTP(early, signedWebhook(t, "whsec_a", "evt_0", "credits.issued", nil))
	if early.Code != http.StatusUnauthorized {
		t.Fatalf("before a secret is set: %d, want 401", early.Code)
	}

	w.SetSigningSecret("whsec_a")
	good := httptest.NewRecorder()
	w.ServeHTTP(good, signedWebhook(t, "whsec_a", "evt_1", "credits.issued", map[string]any{"engagementId": "eng_1"}))
	if good.Code != http.StatusNoContent {
		t.Fatalf("signed webhook: %d, want 204", good.Code)
	}

	forged := httptest.NewRecorder()
	w.ServeHTTP(forged, signedWebhook(t, "whsec_other", "evt_2", "credits.issued", nil))
	if forged.Code != http.StatusUnauthorized {
		t.Fatalf("forged webhook: %d, want 401", forged.Code)
	}

	swapped := signedWebhook(t, "whsec_a", "evt_3", "credits.issued", nil)
	swapped.Header.Set(webhookmodels.HeaderEventID, "evt_other")
	mismatched := httptest.NewRecorder()
	w.ServeHTTP(mismatched, swapped)
	if mismatched.Code != http.StatusUnauthorized {
		t.Fatalf("event id header unlike the body: %d, want 401", mismatched.Code)
	}

	if got := w.Rejected(); got != 3 {
		t.Fatalf("Rejected() = %d, want 3", got)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	event, err := w.WaitFor(ctx, "credits.issued", func(ReceivedWebhook) bool { return true })
	if err != nil || event.EventID != "evt_1" || event.Data["engagementId"] != "eng_1" {
		t.Fatalf("kept %+v, %v; want only evt_1", event, err)
	}
}
