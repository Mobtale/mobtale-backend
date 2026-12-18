package rules

import (
	"strconv"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

// SignedHeaders are the headers one attempt at an event carries. The
// timestamp is the attempt's, so each retry is signed afresh.
func SignedHeaders(secret, eventID string, body []byte, now time.Time) map[string]string {
	ts := now.Unix()
	return map[string]string{
		"Content-Type":         "application/json",
		models.HeaderEventID:   eventID,
		models.HeaderTimestamp: strconv.FormatInt(ts, 10),
		models.HeaderSignature: Signature(secret, ts, body),
	}
}
