package posting

import (
	"errors"
	"testing"
)

func sum(entries []Entry) int64 {
	var s int64
	for _, e := range entries {
		s += e.Amount
	}
	return s
}

func TestValidate(t *testing.T) {
	cases := []struct {
		name    string
		key     string
		entries []Entry
		want    error
	}{
		{"ok", "k1", []Entry{{1, -100}, {2, 100}}, nil},
		{"missing key", " ", []Entry{{1, -100}, {2, 100}}, ErrMissingKey},
		{"no entries", "k1", nil, ErrNoEntries},
		{"zero amount", "k1", []Entry{{1, 0}, {2, 0}}, ErrZeroAmount},
		{"unbalanced", "k1", []Entry{{1, -100}, {2, 99}}, ErrUnbalanced},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Validate(c.key, c.entries); !errors.Is(got, c.want) {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}

func TestHashIgnoresOrderButNotContent(t *testing.T) {
	a := Hash("k", []Entry{{1, -100}, {2, 100}})
	b := Hash("k", []Entry{{2, 100}, {1, -100}})
	c := Hash("k", []Entry{{1, -101}, {2, 101}})
	d := Hash("other", []Entry{{1, -100}, {2, 100}})
	if a != b {
		t.Fatal("hash should not depend on entry order")
	}
	if a == c || a == d {
		t.Fatal("hash should change when amounts or kind change")
	}
}

func TestAccountIDsSortedAndUnique(t *testing.T) {
	got := AccountIDs([]Entry{{5, 1}, {2, -1}, {5, 3}, {9, -3}})
	want := []int64{2, 5, 9}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

// The worked example from the design doc: Rs 10 CPVE, Rs 4 to the user,
// the publisher gets 50% of the remaining Rs 6.
func TestSplitEngagementDesignExample(t *testing.T) {
	s, err := SplitEngagement(1000, 400, 5000)
	if err != nil {
		t.Fatal(err)
	}
	if s.UserCredits != 400 || s.PublisherShare != 300 || s.MobtaleShare != 300 {
		t.Fatalf("unexpected split %+v", s)
	}
}

func TestSplitEngagementAlwaysAddsUp(t *testing.T) {
	for price := int64(1); price <= 2000; price += 7 {
		for _, bps := range []int64{0, 1, 3333, 5000, 6667, 10000} {
			user := price / 3
			s, err := SplitEngagement(price, user, bps)
			if err != nil {
				t.Fatal(err)
			}
			if s.UserCredits+s.PublisherShare+s.MobtaleShare != price {
				t.Fatalf("price=%d bps=%d split=%+v does not add up", price, bps, s)
			}
			if s.PublisherShare < 0 || s.MobtaleShare < 0 {
				t.Fatalf("negative share: %+v", s)
			}
		}
	}
}

func TestSplitEngagementRejectsBadInput(t *testing.T) {
	bad := []struct{ price, user, bps int64 }{
		{0, 0, 5000},
		{100, 101, 5000},
		{100, -1, 5000},
		{100, 10, 10001},
		{100, 10, -1},
	}
	for _, b := range bad {
		if _, err := SplitEngagement(b.price, b.user, b.bps); err == nil {
			t.Fatalf("expected error for %+v", b)
		}
	}
}

func TestVerifiedEngagementBalancesAndSkipsZeroParts(t *testing.T) {
	acc := EngagementAccounts{CampaignBudget: 1, UserCredits: 2, PublisherPayable: 3, MobtaleRevenue: 4}

	s, _ := SplitEngagement(1000, 400, 5000)
	entries, err := VerifiedEngagement(acc, s)
	if err != nil {
		t.Fatal(err)
	}
	if sum(entries) != 0 || len(entries) != 4 {
		t.Fatalf("unexpected entries %v", entries)
	}
	if err := Validate("k", entries); err != nil {
		t.Fatal(err)
	}

	// No user reward and no publisher share: only budget and Mobtale move.
	s2, _ := SplitEngagement(1000, 0, 0)
	entries2, err := VerifiedEngagement(acc, s2)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries2) != 2 || sum(entries2) != 0 {
		t.Fatalf("unexpected entries %v", entries2)
	}
}

func TestVerifiedEngagementRejectsBrokenSplit(t *testing.T) {
	acc := EngagementAccounts{1, 2, 3, 4}
	if _, err := VerifiedEngagement(acc, EngagementSplit{PricePaise: 1000, UserCredits: 400, PublisherShare: 300, MobtaleShare: 299}); err == nil {
		t.Fatal("expected error for a split that does not add up")
	}
}

func TestFundRedeemReverse(t *testing.T) {
	f, err := FundCampaign(1, 2, 50_000)
	if err != nil || sum(f) != 0 {
		t.Fatalf("fund: %v %v", f, err)
	}
	if _, err := FundCampaign(1, 2, 0); err == nil {
		t.Fatal("fund should reject zero")
	}
	r, err := RedeemCredits(3, 4, 400)
	if err != nil || sum(r) != 0 {
		t.Fatalf("redeem: %v %v", r, err)
	}
	rev := Reverse(f)
	for i := range f {
		if rev[i].AccountID != f[i].AccountID || rev[i].Amount != -f[i].Amount {
			t.Fatalf("reverse mismatch: %v vs %v", rev, f)
		}
	}
}
