package rules_test

import (
	"errors"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

func TestResolveMaxGigs(t *testing.T) {
	cases := []struct {
		name      string
		requested *int
		limit     int
		want      int
		wantErr   error
	}{
		{"nothing asked gives the limit", nil, 3, 3, nil},
		{"asked within the limit", intPtr(2), 3, 2, nil},
		{"asked above a lower limit is held to it", intPtr(3), 1, 1, nil},
		{"zero is rejected", intPtr(0), 3, 0, models.ErrInvalidMaxGigs},
		{"above the contract is rejected", intPtr(4), 3, 0, models.ErrInvalidMaxGigs},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := rules.ResolveMaxGigs(tc.requested, tc.limit)
			if got != tc.want || !errors.Is(err, tc.wantErr) {
				t.Fatalf("got %d, %v; want %d, %v", got, err, tc.want, tc.wantErr)
			}
		})
	}
}
