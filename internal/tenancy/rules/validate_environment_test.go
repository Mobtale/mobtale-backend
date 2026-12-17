package rules

import (
	"errors"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

func TestValidateEnvironment(t *testing.T) {
	for _, ok := range []string{"sandbox", "live"} {
		if err := ValidateEnvironment(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "prod", "LIVE"} {
		if err := ValidateEnvironment(bad); !errors.Is(err, models.ErrInvalidEnvironment) {
			t.Errorf("%q: got %v", bad, err)
		}
	}
}
