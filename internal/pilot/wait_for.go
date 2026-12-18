package pilot

import (
	"context"
	"fmt"
)

// WaitFor returns the first received webhook of eventType that matches, or
// fails when ctx ends first.
func (w *WebhookReceiver) WaitFor(ctx context.Context, eventType string, matches func(ReceivedWebhook) bool) (ReceivedWebhook, error) {
	for {
		w.mu.Lock()
		for _, event := range w.received {
			if event.Type == eventType && matches(event) {
				w.mu.Unlock()
				return event, nil
			}
		}
		arrived := w.arrived
		w.mu.Unlock()

		select {
		case <-arrived:
		case <-ctx.Done():
			return ReceivedWebhook{}, fmt.Errorf("wait for %s webhook: %w", eventType, ctx.Err())
		}
	}
}
