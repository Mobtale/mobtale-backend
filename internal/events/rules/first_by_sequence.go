package rules

import "github.com/Mobtale/mobtale-backend/internal/events/models"

// FirstBySequence keeps the first event for each sequence number, in batch
// order, and returns their positions in the batch.
func FirstBySequence(events []models.Event) []int {
	seen := make(map[int64]bool, len(events))
	kept := make([]int, 0, len(events))
	for i, e := range events {
		if seen[*e.Sequence] {
			continue
		}
		seen[*e.Sequence] = true
		kept = append(kept, i)
	}
	return kept
}
