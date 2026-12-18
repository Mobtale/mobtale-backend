package rules

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestCPVEPaise(t *testing.T) {
	cases := []struct {
		name     string
		counts   models.PerformanceCounts
		want     int64
		wantShow bool
	}{
		{"nothing verified", models.PerformanceCounts{SpentPaise: 0, Verified: 0}, 0, false},
		{"exact", models.PerformanceCounts{SpentPaise: 3000, Verified: 3}, 1000, true},
		{"rounds down below half", models.PerformanceCounts{SpentPaise: 1001, Verified: 3}, 334, true},
		{"rounds half up", models.PerformanceCounts{SpentPaise: 5, Verified: 2}, 3, true},
		{"nothing spent", models.PerformanceCounts{SpentPaise: 0, Verified: 4}, 0, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := CPVEPaise(c.counts)
			if got != c.want || ok != c.wantShow {
				t.Fatalf("CPVEPaise() = %d, %v; want %d, %v", got, ok, c.want, c.wantShow)
			}
		})
	}
}
