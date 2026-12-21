package rules

import (
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestEarningsByDayAddsUpEachDay(t *testing.T) {
	first := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	second := first.AddDate(0, 0, 1)
	rows := []models.DailyEarnings{
		{Day: first, Counts: models.EarningsCounts{Verified: 2, EarnedPaise: 600}},
		{Day: first, Counts: models.EarningsCounts{Verified: 1, Reversed: 1, EarnedPaise: 300, ReversedPaise: 300}},
		{Day: second, Counts: models.EarningsCounts{Verified: 1, EarnedPaise: 250}},
	}
	got := EarningsByDay(rows)
	want := []models.DayEarnings{
		{Day: first, Counts: models.EarningsCounts{Verified: 3, Reversed: 1, EarnedPaise: 900, ReversedPaise: 300}},
		{Day: second, Counts: models.EarningsCounts{Verified: 1, EarnedPaise: 250}},
	}
	if len(got) != len(want) {
		t.Fatalf("EarningsByDay() = %+v, want %+v", got, want)
	}
	for i := range want {
		if !got[i].Day.Equal(want[i].Day) || got[i].Counts != want[i].Counts {
			t.Errorf("day %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	if got := EarningsByDay(nil); got == nil || len(got) != 0 {
		t.Errorf("EarningsByDay(nil) = %#v, want an empty list", got)
	}
}
