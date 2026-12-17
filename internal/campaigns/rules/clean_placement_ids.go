package rules

import (
	"slices"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

const maxPlacements = 50

// Returns the ids sorted with duplicates removed.
func CleanPlacementIDs(ids []string) ([]string, error) {
	if len(ids) == 0 || len(ids) > maxPlacements || slices.Contains(ids, "") {
		return nil, models.ErrInvalidPlacements
	}
	cleaned := slices.Clone(ids)
	slices.Sort(cleaned)
	return slices.Compact(cleaned), nil
}
