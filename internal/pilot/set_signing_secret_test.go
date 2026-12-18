package pilot

import "testing"

func TestSetSigningSecretReplacesTheSecret(t *testing.T) {
	w := NewWebhookReceiver()
	w.SetSigningSecret("whsec_old")
	w.SetSigningSecret("whsec_new")
	if w.signingSecret != "whsec_new" {
		t.Fatalf("secret = %q, want the newest", w.signingSecret)
	}
}
