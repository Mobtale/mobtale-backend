package services_test

import (
	"context"
	"testing"
	"time"
)

func TestActiveEndpointsListsEachEnvironmentsLatest(t *testing.T) {
	w, pool := newTestWebhooks(t, downSender{}, testSettings())
	ctx := context.Background()
	publisherID := mustPublisher(t, pool)
	if got, err := w.ActiveEndpoints(ctx, publisherID); err != nil || len(got) != 0 {
		t.Fatalf("before any is set: %+v, %v", got, err)
	}
	for _, set := range []struct{ environment, url string }{
		{"live", "https://old.partner.example/hook"},
		{"live", "https://live.partner.example/hook"},
		{"sandbox", "https://sandbox.partner.example/hook"},
	} {
		if _, err := w.SetEndpoint(ctx, publisherID, set.environment, set.url, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	got, err := w.ActiveEndpoints(ctx, publisherID)
	if err != nil || len(got) != 2 || got[0].Environment != "sandbox" || got[1].URL != "https://live.partner.example/hook" {
		t.Fatalf("got %+v, %v; want sandbox then the newer live endpoint", got, err)
	}
}
