package services_test

import (
	"context"
	"testing"
)

func TestPlacementPublishersMapsEachPlacementToItsPublisher(t *testing.T) {
	tenancy, _ := newTestTenancy(t)
	ctx := context.Background()
	first, second := mustApp(t, tenancy), mustApp(t, tenancy)
	a, err := tenancy.CreatePlacement(ctx, first.ID, "Earn tab", []string{"video_poll"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := tenancy.CreatePlacement(ctx, second.ID, "Earn tab", []string{"video_poll"})
	if err != nil {
		t.Fatal(err)
	}

	got, err := tenancy.PlacementPublishers(ctx, []string{a.ID, b.ID, "plc_missing"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[a.ID] != first.PublisherID || got[b.ID] != second.PublisherID {
		t.Fatalf("got %v, want %s→%s and %s→%s", got, a.ID, first.PublisherID, b.ID, second.PublisherID)
	}
}
