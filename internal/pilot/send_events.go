package pilot

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// SendEvents reports the gig's impression and completion, then sends the
// same batch again, which must count as duplicates.
func (r *Run) SendEvents(ctx context.Context) error {
	at := r.now().UTC().Format(time.RFC3339)
	batch := map[string]any{"events": []map[string]any{
		{"eventId": "pilot-impression-" + r.runID, "sequence": 1, "name": "gig_impression", "occurredAt": at, "deliveryId": r.deliveryID},
		{"eventId": "pilot-completed-" + r.runID, "sequence": 2, "name": "gig_completed", "occurredAt": at, "deliveryId": r.deliveryID, "engagementId": r.engagementID},
	}}
	sent := len(batch["events"].([]map[string]any))

	for attempt, wantAccepted := range []int{sent, 0} {
		var result struct {
			Accepted   int `json:"accepted"`
			Duplicates int `json:"duplicates"`
		}
		if err := r.client.Call(ctx, Request{Method: http.MethodPost, Path: "/v1/events:batch", Bearer: r.sessionToken,
			Headers: r.sdkHeaders(), Body: batch, WantStatus: http.StatusAccepted}, &result); err != nil {
			return err
		}
		if result.Accepted != wantAccepted || result.Accepted+result.Duplicates != sent {
			return fmt.Errorf("events batch %d: %+v, want %d accepted of %d", attempt+1, result, wantAccepted, sent)
		}
	}
	return nil
}
