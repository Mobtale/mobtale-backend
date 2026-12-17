package rules_test

import (
	"strings"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

func TestCheckEvent(t *testing.T) {
	s := testSettings()
	if _, err := rules.CheckEvent(testEvent(0), s); err != nil {
		t.Fatalf("valid event refused: %v", err)
	}
	cases := map[string]func(*models.Event){
		"no eventId":        func(e *models.Event) { e.EventID = "" },
		"long eventId":      func(e *models.Event) { e.EventID = strings.Repeat("e", 65) },
		"no sequence":       func(e *models.Event) { e.Sequence = nil },
		"negative sequence": func(e *models.Event) { e.Sequence = sequence(-1) },
		"unknown name":      func(e *models.Event) { e.Name = "credits_granted" },
		"no occurredAt":     func(e *models.Event) { e.OccurredAt = time.Time{} },
		"long engagementId": func(e *models.Event) { e.EngagementID = strings.Repeat("g", 65) },
		"long deliveryId":   func(e *models.Event) { e.DeliveryToken = strings.Repeat("d", 257) },
		"nested properties": func(e *models.Event) { e.Properties = map[string]any{"a": map[string]any{}} },
	}
	for name, change := range cases {
		e := testEvent(0)
		change(&e)
		if _, err := rules.CheckEvent(e, s); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}
