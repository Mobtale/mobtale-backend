package rules_test

import (
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestStartOfDayUsesTheGivenZone(t *testing.T) {
	kolkata := time.FixedZone("IST", 5*3600+1800)
	cases := []struct {
		name string
		now  time.Time
		want time.Time
	}{
		{"evening UTC is the next day in India", time.Date(2026, 12, 17, 20, 0, 0, 0, time.UTC), time.Date(2026, 12, 18, 0, 0, 0, 0, kolkata)},
		{"morning UTC is the same day in India", time.Date(2026, 12, 17, 5, 0, 0, 0, time.UTC), time.Date(2026, 12, 17, 0, 0, 0, 0, kolkata)},
		{"exactly midnight", time.Date(2026, 12, 17, 0, 0, 0, 0, kolkata), time.Date(2026, 12, 17, 0, 0, 0, 0, kolkata)},
	}
	for _, tc := range cases {
		if got := rules.StartOfDay(tc.now, kolkata); !got.Equal(tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}
