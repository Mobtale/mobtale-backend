package pilot

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestAwaitEventRollupWaitsForBothEvents(t *testing.T) {
	run, api := afterGig(t)
	calls := 0
	api.override("GET /v1/admin/reports/events", func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Query().Get("campaignId") != "cmp_1" || r.URL.Query().Get("from") == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if calls < 3 {
			statusAnswer(http.StatusOK, `{"rows":[{"name":"gig_impression","events":1}]}`)(w, r)
			return
		}
		statusAnswer(http.StatusOK, `{"rows":[{"name":"gig_impression","events":1},{"name":"gig_completed","events":1}]}`)(w, r)
	})
	if err := run.AwaitEventRollup(context.Background()); err != nil || calls != 3 {
		t.Fatalf("err %v after %d calls, want done on the third", err, calls)
	}
}

func TestAwaitEventRollupTimesOut(t *testing.T) {
	run, api := afterGig(t)
	run.settings.WaitTimeout = 20 * time.Millisecond
	api.override("GET /v1/admin/reports/events", statusAnswer(http.StatusOK, `{"rows":[]}`))
	if err := run.AwaitEventRollup(context.Background()); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want a timeout", err)
	}
}
