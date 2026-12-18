package services_test

import (
	"context"
	"testing"
	"time"
)

func TestActiveEndpointIsTheLatestOneSet(t *testing.T) {
	w, pool := newTestWebhooks(t, downSender{}, testSettings())
	ctx := context.Background()
	publisherID := mustPublisher(t, pool)
	if _, found, err := w.ActiveEndpoint(ctx, publisherID, "live"); err != nil || found {
		t.Fatalf("before any is set: found %v, err %v", found, err)
	}
	if _, err := w.SetEndpoint(ctx, publisherID, "live", "https://old.partner.example/hook", time.Now()); err != nil {
		t.Fatal(err)
	}
	latest, err := w.SetEndpoint(ctx, publisherID, "live", "https://new.partner.example/hook", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	got, found, err := w.ActiveEndpoint(ctx, publisherID, "live")
	if err != nil || !found || got.ID != latest.Endpoint.ID || got.URL != "https://new.partner.example/hook" {
		t.Fatalf("got %+v, found %v, err %v; want the newer endpoint", got, found, err)
	}
	if _, found, err := w.ActiveEndpoint(ctx, publisherID, "sandbox"); err != nil || found {
		t.Fatalf("sandbox: found %v, err %v; want none", found, err)
	}
}
