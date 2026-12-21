package rules_test

import (
	"errors"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/redemption/models"
	"github.com/Mobtale/mobtale-backend/internal/redemption/rules"
)

func TestCheckOrderTotal(t *testing.T) {
	ok, zero, huge := int64(149900), int64(0), int64(10_000_000_000_001)
	if rules.CheckOrderTotal(nil) != nil || rules.CheckOrderTotal(&ok) != nil {
		t.Fatal("a missing or ordinary total is refused")
	}
	for _, bad := range []*int64{&zero, &huge} {
		if err := rules.CheckOrderTotal(bad); !errors.Is(err, models.ErrInvalidOrderTotal) {
			t.Errorf("%d: %v", *bad, err)
		}
	}
}
