package httpx

import (
	"testing"
	"time"
)

func TestCORSPolicyAllowsOnlyListedOrigins(t *testing.T) {
	p := NewCORSPolicy([]string{"https://gigs.mobtale.com", "http://localhost:5173"}, time.Minute)
	cases := []struct {
		origin string
		want   bool
	}{
		{"https://gigs.mobtale.com", true},
		{"http://localhost:5173", true},
		{"https://gigs.mobtale.com.evil.example", false},
		{"http://gigs.mobtale.com", false},
		{"null", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := p.Allows(tc.origin); got != tc.want {
			t.Errorf("Allows(%q) = %v, want %v", tc.origin, got, tc.want)
		}
	}
	if !p.IsOn() {
		t.Error("a policy with origins should be on")
	}
}

func TestZeroCORSPolicyAllowsNothing(t *testing.T) {
	var p CORSPolicy
	if p.IsOn() || p.Allows("https://gigs.mobtale.com") {
		t.Fatal("the zero policy must allow no origin")
	}
}
