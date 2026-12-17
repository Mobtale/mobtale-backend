package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestIsKnownStatus(t *testing.T) {
	for _, s := range []string{"draft", "active", "paused", "ended"} {
		if !rules.IsKnownStatus(s) {
			t.Errorf("%q: want known", s)
		}
	}
	for _, s := range []string{"", "Active", "live", "deleted"} {
		if rules.IsKnownStatus(s) {
			t.Errorf("%q: want unknown", s)
		}
	}
}
