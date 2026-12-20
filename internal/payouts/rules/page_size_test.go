package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/payouts/rules"
)

func TestPageSize(t *testing.T) {
	for _, tt := range []struct{ requested, want int }{{0, 20}, {5, 5}, {100, 100}, {500, 100}} {
		if got := rules.PageSize(tt.requested, 20, 100); got != tt.want {
			t.Errorf("PageSize(%d) = %d, want %d", tt.requested, got, tt.want)
		}
	}
}
