package rules_test

import (
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

func TestDayRangeOf(t *testing.T) {
	kolkata, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}
	r := rules.DayRangeOf(time.Date(2026, 12, 16, 23, 0, 0, 0, kolkata), time.Date(2026, 12, 17, 1, 0, 0, 0, kolkata), kolkata)
	if r.FirstDay != time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC) || r.LastDay != time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC) {
		t.Fatalf("days %v to %v", r.FirstDay, r.LastDay)
	}
	if !r.Start.Equal(time.Date(2026, 12, 15, 18, 30, 0, 0, time.UTC)) || !r.End.Equal(time.Date(2026, 12, 17, 18, 30, 0, 0, time.UTC)) {
		t.Fatalf("instants %v to %v", r.Start.UTC(), r.End.UTC())
	}

	london, err := time.LoadLocation("Europe/London")
	if err != nil {
		t.Fatal(err)
	}
	clockChange := rules.DayRangeOf(time.Date(2026, 3, 29, 12, 0, 0, 0, london), time.Date(2026, 3, 29, 12, 0, 0, 0, london), london)
	if got := clockChange.End.Sub(clockChange.Start); got != 23*time.Hour {
		t.Fatalf("the day clocks go forward lasts %v, want 23h", got)
	}
}
