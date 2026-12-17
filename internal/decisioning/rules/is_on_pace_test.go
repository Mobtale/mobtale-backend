package rules_test

import (
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

func TestIsOnPace(t *testing.T) {
	sixAM := time.Date(2026, 12, 17, 6, 0, 0, 0, time.UTC)
	cases := []struct {
		name  string
		c     models.Candidate
		slack int64
		want  bool
	}{
		{"no daily budget is never paced", models.Candidate{PricePaise: 1000, SpentTodayPaise: 50_000}, 0, true},
		{"first engagement of the day always serves", models.Candidate{PricePaise: 1000, DailyBudgetPaise: paise(24_000)}, 0, true},
		{"behind pace serves", models.Candidate{PricePaise: 1000, DailyBudgetPaise: paise(24_000), SpentTodayPaise: 2_000}, 0, true},
		{"exactly on pace serves", models.Candidate{PricePaise: 1000, DailyBudgetPaise: paise(24_000), SpentTodayPaise: 5_000}, 0, true},
		{"ahead of pace waits", models.Candidate{PricePaise: 1000, DailyBudgetPaise: paise(24_000), SpentTodayPaise: 6_000}, 0, false},
		{"slack lets it run ahead", models.Candidate{PricePaise: 1000, DailyBudgetPaise: paise(24_000), SpentTodayPaise: 6_000}, 1000, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := rules.IsOnPace(tc.c, sixAM, time.UTC, tc.slack); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
