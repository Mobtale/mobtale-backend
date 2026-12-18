package pilot

import "testing"

func TestNewWebhookReceiverStartsEmpty(t *testing.T) {
	w := NewWebhookReceiver()
	if w.arrived == nil || len(w.received) != 0 || w.signingSecret != "" {
		t.Fatalf("new receiver %+v", w)
	}
}
