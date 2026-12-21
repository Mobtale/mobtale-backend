package rules

import (
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

func TestPhaseOf(t *testing.T) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	past, future := now.Add(-time.Hour), now.Add(time.Hour)
	cases := []struct {
		name     string
		status   string
		startsAt time.Time
		endsAt   *time.Time
		want     string
	}{
		{"ended", models.StatusEnded, past, nil, models.PhaseEnded},
		{"paused", models.StatusPaused, past, &future, models.PhasePaused},
		{"active, not started", models.StatusActive, future, nil, models.PhaseUpcoming},
		{"active, serving", models.StatusActive, past, &future, models.PhaseRunning},
		{"active, no end", models.StatusActive, past, nil, models.PhaseRunning},
		{"active, past its end", models.StatusActive, past.Add(-time.Hour), &now, models.PhaseEnded},
	}
	for _, c := range cases {
		if got := PhaseOf(c.status, c.startsAt, c.endsAt, now); got != c.want {
			t.Errorf("%s: PhaseOf() = %q, want %q", c.name, got, c.want)
		}
	}
}
