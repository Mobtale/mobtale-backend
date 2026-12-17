package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestValidateDailyBudget(t *testing.T) {
	paise := func(v int64) *int64 { return &v }
	cases := []struct {
		name  string
		daily *int64
		ok    bool
	}{
		{"no daily budget", nil, true},
		{"exactly one engagement", paise(1000), true},
		{"many engagements", paise(50000), true},
		{"one paisa short", paise(999), false},
		{"zero", paise(0), false},
		{"negative", paise(-1000), false},
	}
	for _, tc := range cases {
		err := rules.ValidateDailyBudget(tc.daily, 1000)
		if tc.ok && err != nil {
			t.Errorf("%s: %v", tc.name, err)
		}
		if !tc.ok {
			wantErr(t, tc.name, err, models.ErrInvalidDailyBudget)
		}
	}
}
