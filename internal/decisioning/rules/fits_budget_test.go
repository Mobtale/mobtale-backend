package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

func TestFitsBudget(t *testing.T) {
	cases := []struct {
		name string
		c    models.Candidate
		held int64
		want bool
	}{
		{"room left", models.Candidate{PricePaise: 1000, BudgetPaise: 5000}, 3000, true},
		{"exactly enough", models.Candidate{PricePaise: 1000, BudgetPaise: 5000}, 4000, true},
		{"holds use up the budget", models.Candidate{PricePaise: 1000, BudgetPaise: 5000}, 4001, false},
		{"daily budget has room", models.Candidate{PricePaise: 1000, BudgetPaise: 50_000, DailyBudgetPaise: paise(5000), SpentTodayPaise: 2000}, 2000, true},
		{"holds use up the daily budget", models.Candidate{PricePaise: 1000, BudgetPaise: 50_000, DailyBudgetPaise: paise(5000), SpentTodayPaise: 2000}, 2001, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := rules.FitsBudget(tc.c, tc.held); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
