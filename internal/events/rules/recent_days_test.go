package rules_test

import (
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

func TestRecentDays(t *testing.T) {
	kolkata, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}
	justAfterMidnight := time.Date(2026, 12, 17, 0, 10, 0, 0, kolkata)
	r := rules.RecentDays(justAfterMidnight, time.Hour, kolkata)
	if r.FirstDay != time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC) || r.LastDay != time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC) {
		t.Fatalf("just after midnight: %v to %v, want yesterday and today", r.FirstDay, r.LastDay)
	}
	midday := rules.RecentDays(time.Date(2026, 12, 17, 12, 0, 0, 0, kolkata), time.Hour, kolkata)
	if midday.FirstDay != midday.LastDay {
		t.Fatalf("midday: %v to %v, want today only", midday.FirstDay, midday.LastDay)
	}
}
