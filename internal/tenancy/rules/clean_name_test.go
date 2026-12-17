package rules

import (
	"errors"
	"strings"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

func TestCleanName(t *testing.T) {
	cases := []struct {
		name    string
		want    string
		wantErr bool
	}{
		{"Acme", "Acme", false},
		{"  Acme Foods  ", "Acme Foods", false},
		{strings.Repeat("é", 120), strings.Repeat("é", 120), false},
		{"", "", true},
		{"   ", "", true},
		{strings.Repeat("a", 121), "", true},
	}
	for _, c := range cases {
		got, err := CleanName(c.name)
		if c.wantErr {
			if !errors.Is(err, models.ErrInvalidName) {
				t.Errorf("CleanName(%q) err = %v, want ErrInvalidName", c.name, err)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("CleanName(%q) = %q, %v; want %q", c.name, got, err, c.want)
		}
	}
}
