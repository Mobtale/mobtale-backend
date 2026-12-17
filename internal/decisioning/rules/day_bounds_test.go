package rules_test

import (
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

func TestDayBoundsUseTheLocalDay(t *testing.T) {
	kolkata, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}
	// 20:00 UTC on Dec 17 is 01:30 on Dec 18 in Kolkata.
	start, end := rules.DayBounds(time.Date(2026, 12, 17, 20, 0, 0, 0, time.UTC), kolkata)
	if want := time.Date(2026, 12, 18, 0, 0, 0, 0, kolkata); !start.Equal(want) {
		t.Fatalf("start %v, want %v", start, want)
	}
	if end.Sub(start) != 24*time.Hour {
		t.Fatalf("day is %v long", end.Sub(start))
	}
}

func TestDayBoundsFollowClockChanges(t *testing.T) {
	london, err := time.LoadLocation("Europe/London")
	if err != nil {
		t.Fatal(err)
	}
	start, end := rules.DayBounds(time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC), london)
	if end.Sub(start) != 23*time.Hour {
		t.Fatalf("the day clocks go forward is %v long, want 23h", end.Sub(start))
	}
}
