package rules

import (
	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// CheckBatch returns each event's properties as JSON, in batch order, or the
// first problem found.
func CheckBatch(events []models.Event, s models.Settings) ([][]byte, error) {
	if len(events) == 0 {
		return nil, models.ErrEmptyBatch
	}
	if len(events) > s.MaxBatchEvents {
		return nil, models.ErrBatchTooLarge
	}
	properties := make([][]byte, len(events))
	for i, e := range events {
		encoded, err := CheckEvent(e, s)
		if err != nil {
			return nil, models.InvalidEventError{Index: i, Reason: err.Error()}
		}
		properties[i] = encoded
	}
	return properties, nil
}
