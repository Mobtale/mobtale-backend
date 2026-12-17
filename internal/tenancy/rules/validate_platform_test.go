package rules

import (
	"errors"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

func TestValidatePlatform(t *testing.T) {
	for _, ok := range []string{"android", "ios", "web"} {
		if err := ValidatePlatform(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "Android", "windows"} {
		if err := ValidatePlatform(bad); !errors.Is(err, models.ErrInvalidPlatform) {
			t.Errorf("%q: got %v", bad, err)
		}
	}
}
