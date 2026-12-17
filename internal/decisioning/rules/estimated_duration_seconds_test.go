package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

func TestEstimatedDurationSecondsRoundsUp(t *testing.T) {
	for ms, want := range map[int]int{15000: 15, 15001: 16, 1: 1, 0: 1} {
		if got := rules.EstimatedDurationSeconds(ms); got != want {
			t.Errorf("%d ms: got %d, want %d", ms, got, want)
		}
	}
}
