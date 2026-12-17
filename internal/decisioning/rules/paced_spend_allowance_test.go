package rules_test

import (
	"math"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

func TestPacedSpendAllowance(t *testing.T) {
	start := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)
	cases := []struct {
		name  string
		daily int64
		now   time.Time
		slack int64
		want  int64
	}{
		{"start of day is the slack only", 24_000, start, 1000, 2_400},
		{"a quarter of the day", 24_000, start.Add(6 * time.Hour), 0, 6_000},
		{"a quarter plus 10% slack", 24_000, start.Add(6 * time.Hour), 1000, 8_400},
		{"never more than the daily budget", 24_000, start.Add(23 * time.Hour), 5000, 24_000},
		{"before the day is the slack only", 24_000, start.Add(-time.Hour), 0, 0},
		{"rounds down", 100, start.Add(time.Hour), 0, 4},
		{"huge budgets do not overflow", math.MaxInt64, start.Add(12 * time.Hour), 0, math.MaxInt64 / 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := rules.PacedSpendAllowance(tc.daily, tc.now, start, end, tc.slack); got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}
