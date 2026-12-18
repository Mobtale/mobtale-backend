package pilot

func (w *WebhookReceiver) Rejected() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.rejected
}
