package pilot

import (
	"encoding/json"
	"io"
	"net/http"

	webhookmodels "github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

// maxWebhookBodyBytes is far above any webhook the API sends.
const maxWebhookBodyBytes = 1 << 20

// ServeHTTP answers 401 to a bad signature, so the API would retry it, and
// 204 to a good one.
func (w *WebhookReceiver) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBodyBytes))
	if err != nil {
		rw.WriteHeader(http.StatusBadRequest)
		return
	}
	var event ReceivedWebhook
	decodeErr := json.Unmarshal(body, &event)

	w.mu.Lock()
	defer w.mu.Unlock()
	signed := IsValidSignature(w.signingSecret, r.Header.Get(webhookmodels.HeaderTimestamp), body, r.Header.Get(webhookmodels.HeaderSignature))
	if w.signingSecret == "" || !signed || decodeErr != nil || event.EventID != r.Header.Get(webhookmodels.HeaderEventID) {
		w.rejected++
		rw.WriteHeader(http.StatusUnauthorized)
		return
	}
	w.received = append(w.received, event)
	close(w.arrived)
	w.arrived = make(chan struct{})
	rw.WriteHeader(http.StatusNoContent)
}
