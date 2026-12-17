package rules_test

import (
	"math"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestValidatePricing(t *testing.T) {
	cases := []struct {
		name                       string
		price, reward, creditValue int64
		ok                         bool
	}{
		{"Rs 10 price, 4 credits at Rs 1", 1000, 4, 100, true},
		{"reward worth 1 paisa less than price", 1000, 9, 111, true},
		{"reward worth exactly the price", 1000, 10, 100, false},
		{"reward worth more than the price", 1000, 11, 100, false},
		{"reward rounds up to the price", 1001, 11, 91, false},
		{"huge reward cannot overflow", 1000, math.MaxInt64, 100, false},
		{"zero price", 0, 1, 100, false},
		{"zero reward", 1000, 0, 100, false},
		{"zero credit value", 1000, 1, 0, false},
	}
	for _, tc := range cases {
		err := rules.ValidatePricing(tc.price, tc.reward, tc.creditValue)
		if tc.ok && err != nil {
			t.Errorf("%s: %v", tc.name, err)
		}
		if !tc.ok {
			wantErr(t, tc.name, err, models.ErrInvalidPricing)
		}
	}
}
