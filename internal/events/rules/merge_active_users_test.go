package rules_test

import (
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

func TestMergeActiveUsers(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }
	got := rules.MergeActiveUsers(
		[]models.DailyAudience{{Day: day(20), UsersReached: 3}},
		[]models.DayCount{{Day: day(21), Count: 7}, {Day: day(20), Count: 9}, {Day: day(19), Count: 2}},
	)
	if len(got) != 3 || !got[0].Day.Equal(day(19)) || got[0].ActiveUsers != 2 ||
		got[1].UsersReached != 3 || got[1].ActiveUsers != 9 || got[2].ActiveUsers != 7 {
		t.Fatalf("merged %+v", got)
	}
}
