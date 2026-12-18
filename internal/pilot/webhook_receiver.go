package pilot

import "sync"

// WebhookReceiver stands in for a partner backend: it keeps every webhook
// whose signature checks out and counts the rest.
type WebhookReceiver struct {
	mu            sync.Mutex
	signingSecret string
	received      []ReceivedWebhook
	rejected      int
	// arrived is closed and replaced on each webhook, waking every waiter.
	arrived chan struct{}
}
