package posting

import (
	"errors"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

func TestValidate(t *testing.T) {
	cases := []struct {
		name    string
		key     string
		entries []models.Entry
		want    error
	}{
		{"balanced", "k1", []models.Entry{{AccountID: 1, Amount: -100}, {AccountID: 2, Amount: 100}}, nil},
		{"missing key", " ", []models.Entry{{AccountID: 1, Amount: -100}, {AccountID: 2, Amount: 100}}, models.ErrMissingIdempotencyKey},
		{"no entries", "k1", nil, models.ErrNoEntries},
		{"zero amount", "k1", []models.Entry{{AccountID: 1, Amount: 0}, {AccountID: 2, Amount: 0}}, models.ErrZeroAmount},
		{"unbalanced", "k1", []models.Entry{{AccountID: 1, Amount: -100}, {AccountID: 2, Amount: 99}}, models.ErrUnbalanced},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Validate(c.key, c.entries); !errors.Is(got, c.want) {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}
