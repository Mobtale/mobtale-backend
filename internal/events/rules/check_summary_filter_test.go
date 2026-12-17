package rules_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

func TestCheckSummaryFilter(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }
	cases := []struct {
		name   string
		filter models.SummaryFilter
		want   error
	}{
		{"one day", models.SummaryFilter{From: day(17), To: day(17)}, nil},
		{"seven days", models.SummaryFilter{From: day(11), To: day(17), Environment: "live"}, nil},
		{"eight days", models.SummaryFilter{From: day(10), To: day(17)}, models.ErrSummaryRangeTooLong},
		{"backwards", models.SummaryFilter{From: day(17), To: day(16)}, models.ErrInvalidSummaryRange},
		{"no from", models.SummaryFilter{To: day(16)}, models.ErrInvalidSummaryRange},
		{"bad environment", models.SummaryFilter{From: day(17), To: day(17), Environment: "prod"}, models.ErrInvalidEnvironment},
	}
	for _, tc := range cases {
		if err := rules.CheckSummaryFilter(tc.filter, 7); !errors.Is(err, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, err, tc.want)
		}
	}
}
