package rules

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestTotalPerformanceAddsEveryRow(t *testing.T) {
	rows := []models.DailyPerformance{
		{Counts: models.PerformanceCounts{Served: 10, Impressions: 8, Starts: 5, Verified: 3, Reversed: 1, Rejected: 2, SpentPaise: 3000}},
		{Counts: models.PerformanceCounts{Served: 4, Impressions: 4, Starts: 2, Verified: 1, SpentPaise: 1500}},
	}
	want := models.PerformanceCounts{Served: 14, Impressions: 12, Starts: 7, Verified: 4, Reversed: 1, Rejected: 2, SpentPaise: 4500}
	if got := TotalPerformance(rows); got != want {
		t.Fatalf("TotalPerformance() = %+v, want %+v", got, want)
	}
	if got := TotalPerformance(nil); got != (models.PerformanceCounts{}) {
		t.Fatalf("TotalPerformance(nil) = %+v, want zero", got)
	}
}
