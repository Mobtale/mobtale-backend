package pilot

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestWaitForReturnsAMatchThatArrivesLater(t *testing.T) {
	w := NewWebhookReceiver()
	w.SetSigningSecret("whsec_a")
	go func() {
		time.Sleep(20 * time.Millisecond)
		w.ServeHTTP(nopRecorder(), signedWebhook(t, "whsec_a", "evt_1", "credits.redeemed", map[string]any{"redemptionId": "rdm_other"}))
		w.ServeHTTP(nopRecorder(), signedWebhook(t, "whsec_a", "evt_2", "credits.redeemed", map[string]any{"redemptionId": "rdm_1"}))
	}()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	event, err := w.WaitFor(ctx, "credits.redeemed", func(e ReceivedWebhook) bool { return e.Data["redemptionId"] == "rdm_1" })
	if err != nil || event.EventID != "evt_2" {
		t.Fatalf("got %+v, %v; want evt_2", event, err)
	}
}

func TestWaitForGivesUpWhenTheContextEnds(t *testing.T) {
	w := NewWebhookReceiver()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := w.WaitFor(ctx, "campaign.paused", func(ReceivedWebhook) bool { return true }); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want the deadline", err)
	}
}
