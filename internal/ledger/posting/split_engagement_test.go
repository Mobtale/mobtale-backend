package posting

import "testing"

func TestSplitEngagementMatchesDesignDocExample(t *testing.T) {
	split, err := SplitEngagement(1000, 400, 5000)
	if err != nil {
		t.Fatal(err)
	}
	if split.UserCredits != 400 || split.PublisherShare != 300 || split.MobtaleShare != 300 {
		t.Fatalf("unexpected split %+v", split)
	}
}

func TestSplitEngagementAlwaysAddsUp(t *testing.T) {
	for price := int64(1); price <= 2000; price += 7 {
		for _, bps := range []int64{0, 1, 3333, 5000, 6667, 10000} {
			split, err := SplitEngagement(price, price/3, bps)
			if err != nil {
				t.Fatal(err)
			}
			if !split.AddsUp() || split.PublisherShare < 0 || split.MobtaleShare < 0 {
				t.Fatalf("price=%d bps=%d split=%+v", price, bps, split)
			}
		}
	}
}

func TestSplitEngagementRejectsInvalidInput(t *testing.T) {
	invalid := []struct{ price, user, bps int64 }{
		{0, 0, 5000},
		{100, 101, 5000},
		{100, -1, 5000},
		{100, 10, 10001},
		{100, 10, -1},
	}
	for _, in := range invalid {
		if _, err := SplitEngagement(in.price, in.user, in.bps); err == nil {
			t.Fatalf("expected error for %+v", in)
		}
	}
}
