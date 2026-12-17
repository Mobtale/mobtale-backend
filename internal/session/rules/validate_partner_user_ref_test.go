package rules

import (
	"errors"
	"strings"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
)

func TestValidatePartnerUserRef(t *testing.T) {
	cases := map[string]bool{
		"u_123":                  true,
		"8b1f0c2e-9a7d":          true,
		strings.Repeat("é", 128): true,
		"":                       false,
		" u_1":                   false,
		"u_1 ":                   false,
		"person@example.com":     false,
		"tab\there":              false,
		strings.Repeat("x", 129): false,
	}
	for ref, ok := range cases {
		err := ValidatePartnerUserRef(ref)
		if ok && err != nil {
			t.Errorf("%q: unexpected error %v", ref, err)
		}
		if !ok && !errors.Is(err, models.ErrInvalidPartnerUserRef) {
			t.Errorf("%q: err = %v, want ErrInvalidPartnerUserRef", ref, err)
		}
	}
}
