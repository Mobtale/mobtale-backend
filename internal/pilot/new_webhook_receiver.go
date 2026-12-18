package pilot

func NewWebhookReceiver() *WebhookReceiver {
	return &WebhookReceiver{arrived: make(chan struct{})}
}
