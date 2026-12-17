package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

func TestIsKnownEventName(t *testing.T) {
	for _, name := range []string{models.EventSDKInitialized, models.EventGigCompleted, models.EventErrorOccurred} {
		if !rules.IsKnownEventName(name) {
			t.Errorf("%s refused", name)
		}
	}
	for _, name := range []string{"", "credits_granted", "GIG_IMPRESSION"} {
		if rules.IsKnownEventName(name) {
			t.Errorf("%q accepted", name)
		}
	}
}
