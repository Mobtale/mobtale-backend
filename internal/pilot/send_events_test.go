package pilot

import (
	"context"
	"net/http"
	"testing"
)

func TestSendEventsWantsTheRepeatCountedAsDuplicates(t *testing.T) {
	run, api := afterGig(t)
	if err := run.SendEvents(context.Background()); err != nil {
		t.Fatal(err)
	}
	events := api.body("POST /v1/events:batch")["events"].([]any)
	if len(events) != 2 || events[0].(map[string]any)["deliveryId"] != "dlv_1" || events[1].(map[string]any)["engagementId"] != "eng_1" {
		t.Fatalf("events %v", events)
	}

	api.override("POST /v1/events:batch", statusAnswer(http.StatusAccepted, `{"accepted":2,"duplicates":0}`))
	if err := run.SendEvents(context.Background()); err == nil {
		t.Fatal("a repeat accepted twice passed")
	}
}
