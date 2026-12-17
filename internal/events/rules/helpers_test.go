package rules_test

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func testSettings() models.Settings {
	return models.Settings{
		MaxBatchEvents: 3, MaxPropertiesBytes: 200, MaxPropertyKeys: 3, MaxPropertyStringLength: 10,
		RateWindow: time.Minute, SessionLimit: 10,
	}
}

func sequence(n int64) *int64 { return &n }

func testEvent(seq int64) models.Event {
	return models.Event{
		EventID: "e-1", Sequence: sequence(seq), Name: models.EventGigImpression,
		OccurredAt: time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC),
	}
}
