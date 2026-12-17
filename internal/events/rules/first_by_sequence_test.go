package rules_test

import (
	"slices"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

func TestFirstBySequence(t *testing.T) {
	events := []models.Event{testEvent(4), testEvent(2), testEvent(4), testEvent(7), testEvent(2)}
	if got := rules.FirstBySequence(events); !slices.Equal(got, []int{0, 1, 3}) {
		t.Fatalf("got %v", got)
	}
}
