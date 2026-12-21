package rules

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestTotalEarningsAddsEveryRow(t *testing.T) {
	rows := []models.DailyEarnings{
		{Counts: models.EarningsCounts{Verified: 3, Reversed: 1, EarnedPaise: 1500, ReversedPaise: 500}},
		{Counts: models.EarningsCounts{Verified: 2, EarnedPaise: 800}},
	}
	want := models.EarningsCounts{Verified: 5, Reversed: 1, EarnedPaise: 2300, ReversedPaise: 500}
	if got := TotalEarnings(rows); got != want {
		t.Fatalf("TotalEarnings() = %+v, want %+v", got, want)
	}
	if got := TotalEarnings(nil); got != (models.EarningsCounts{}) {
		t.Fatalf("TotalEarnings(nil) = %+v, want zero", got)
	}
}
