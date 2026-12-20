package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestRefundablePaiseKeepsWhatIsHeld(t *testing.T) {
	cases := []struct{ left, held, want int64 }{
		{5000, 0, 5000},
		{5000, 1000, 4000},
		{1000, 1000, 0},
		{500, 1000, 0},
		{0, 0, 0},
	}
	for _, c := range cases {
		if got := rules.RefundablePaise(c.left, c.held); got != c.want {
			t.Errorf("RefundablePaise(%d, %d) = %d, want %d", c.left, c.held, got, c.want)
		}
	}
}
