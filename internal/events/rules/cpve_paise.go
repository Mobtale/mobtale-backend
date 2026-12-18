package rules

import "github.com/Mobtale/mobtale-backend/internal/events/models"

// CPVEPaise is the cost per verified engagement, rounded to the nearest paisa
// with halves up. It reports false when nothing was verified.
func CPVEPaise(c models.PerformanceCounts) (int64, bool) {
	if c.Verified <= 0 {
		return 0, false
	}
	return (c.SpentPaise + c.Verified/2) / c.Verified, true
}
