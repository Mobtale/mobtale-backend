package rules_test

import (
	"errors"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

func TestCheckBatch(t *testing.T) {
	s := testSettings()
	properties, err := rules.CheckBatch([]models.Event{testEvent(0), testEvent(1)}, s)
	if err != nil || len(properties) != 2 || string(properties[1]) != "{}" {
		t.Fatalf("valid batch: %q, %v", properties, err)
	}
	if _, err := rules.CheckBatch(nil, s); !errors.Is(err, models.ErrEmptyBatch) {
		t.Errorf("empty batch: %v", err)
	}
	if _, err := rules.CheckBatch([]models.Event{testEvent(0), testEvent(1), testEvent(2), testEvent(3)}, s); !errors.Is(err, models.ErrBatchTooLarge) {
		t.Errorf("batch over the limit: %v", err)
	}
	bad := testEvent(1)
	bad.Name = "nope"
	_, err = rules.CheckBatch([]models.Event{testEvent(0), bad}, s)
	var invalid models.InvalidEventError
	if !errors.As(err, &invalid) || !errors.Is(err, models.ErrInvalidEvent) || invalid.Index != 1 || err.Error() != "events[1]: name is not a known event" {
		t.Errorf("bad second event: %v", err)
	}
}
