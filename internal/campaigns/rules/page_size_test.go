package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestPageSize(t *testing.T) {
	cases := []struct{ requested, want int }{{0, 20}, {-3, 20}, {1, 1}, {50, 50}, {100, 100}, {101, 100}, {5000, 100}}
	for _, tc := range cases {
		if got := rules.PageSize(tc.requested, 20, 100); got != tc.want {
			t.Errorf("requested %d: got %d, want %d", tc.requested, got, tc.want)
		}
	}
}
