package pilot

import (
	"net/http/httptest"
	"testing"
)

func TestRejectedCountsEachBadWebhook(t *testing.T) {
	w := NewWebhookReceiver()
	w.SetSigningSecret("whsec_a")
	if w.Rejected() != 0 {
		t.Fatalf("new receiver rejected %d", w.Rejected())
	}
	for range 2 {
		w.ServeHTTP(httptest.NewRecorder(), signedWebhook(t, "whsec_b", "evt_1", "credits.issued", nil))
	}
	if got := w.Rejected(); got != 2 {
		t.Fatalf("Rejected() = %d, want 2", got)
	}
}
