package pilot

func (w *WebhookReceiver) SetSigningSecret(secret string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.signingSecret = secret
}
